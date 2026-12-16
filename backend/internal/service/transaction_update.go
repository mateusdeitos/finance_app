package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/finance_app/backend/internal/domain"
	"github.com/finance_app/backend/pkg/applog"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/samber/lo"
)

// cloneTransactionForUpdate returns a copy of t that is deep enough for the
// update loop to mutate freely without touching the original. The loop mutates
// row-level fields plus the Tags and LinkedTransactions slices — including
// LinkedTransactions[i].Date/.Description in the non-linked propagation path —
// so those backing arrays must not be shared with the pristine snapshot.
// Pointer fields (TransactionRecurrence, InstallmentNumber, CategoryID, ...) are
// only ever reassigned, never mutated in place on the clone, so sharing them is
// safe; the shared TransactionRecurrence is intentionally mutated in place when
// shrinking the original recurrence.
func cloneTransactionForUpdate(t *domain.Transaction) *domain.Transaction {
	if t == nil {
		return nil
	}

	clone := *t
	clone.Tags = slices.Clone(t.Tags)
	clone.SettlementsFromSource = slices.Clone(t.SettlementsFromSource)

	if t.LinkedTransactions != nil {
		clone.LinkedTransactions = make([]domain.Transaction, len(t.LinkedTransactions))
		for i := range t.LinkedTransactions {
			lt := t.LinkedTransactions[i]
			lt.Tags = slices.Clone(t.LinkedTransactions[i].Tags)
			lt.LinkedTransactions = slices.Clone(t.LinkedTransactions[i].LinkedTransactions)
			clone.LinkedTransactions[i] = lt
		}
	}

	return &clone
}

func (s *transactionService) Update(ctx context.Context, id, userID int, req *domain.TransactionUpdateRequest) error {
	ctx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(ctx)

	previousTransaction, err := s.getByID(ctx, userID, id)
	if err != nil {
		return err
	}

	if errs := s.validateUpdateTransactionRequest(ctx, userID, *previousTransaction, req); len(errs) > 0 {
		return pkgErrors.ServiceErrors(errs)
	}

	sourceIDs, err := s.transactionRepo.GetSourceTransactionIDs(ctx, previousTransaction.ID)
	if err != nil {
		return pkgErrors.Internal("failed to get source transaction IDs", err)
	}
	isLinkedTxEdit := len(sourceIDs) > 0

	prevDate := domain.Date{Time: previousTransaction.Date}
	date := lo.CoalesceOrEmpty(req.Date, &prevDate)
	dateDiff := lo.FromPtr(date).Time.Sub(previousTransaction.Date)
	dateDiffDays := int(dateDiff.Hours() / 24)

	data := &transactionUpdateData{
		userID:                 userID,
		req:                    req,
		previousTransaction:    *previousTransaction,
		currentTransaction:     cloneTransactionForUpdate(previousTransaction),
		sourceIDs:              sourceIDs,
		transactions:           []*domain.Transaction{},
		transactionIDsToRemove: make(map[int]bool),
		isLinkedTxEdit:         isLinkedTxEdit,
	}

	err = s.resolveUpdateScenario(ctx, data, previousTransaction)
	if err != nil {
		return err
	}

	errs := s.createTags(ctx, userID, req.Tags)
	if len(errs) > 0 {
		return pkgErrors.ServiceErrors(errs)
	}

	// carrega todas transações e parcelas
	err = s.fetchRelatedTransactions(ctx, data)
	if err != nil {
		return err
	}

	// atualiza/remove a recorrência de acordo com o recurrenceSettings enviado
	err = s.handlerRecurrenceUpdate(ctx, data)
	if err != nil {
		return err
	}

	// normaliza as parcelas de acordo com as recorrências atualizadas
	err = s.normalizeInstallments(ctx, data)
	if err != nil {
		return err
	}

	// faz um resync nas transações vinculadas de acordo com o split enviado
	err = s.rebuildTransactions(ctx, data)
	if err != nil {
		return err
	}

	for i := range data.transactions {
		if !s.shouldUpdateTransactionBasedOnPropagationSettings(data.transactions[i], data) {
			continue
		}

		own := data.transactions[i]
		if own == nil {
			return pkgErrors.Internal(fmt.Sprintf("ownTransactions index %d not found", i), nil)
		}

		if lo.FromPtr(req.AccountID) > 0 {
			own.AccountID = *req.AccountID
		}

		if lo.FromPtr(req.CategoryID) > 0 && !own.Type.IsTransfer() {
			own.CategoryID = req.CategoryID
		}

		if req.Amount != nil && *req.Amount > 0 {
			own.Amount = *req.Amount
			s.syncSharedAccountMirrorAmount(data, own, *req.Amount)
		}

		if req.Date != nil && !req.Date.IsZero() {
			own.Date = own.Date.AddDate(0, 0, dateDiffDays)

			if !isLinkedTxEdit {
				for i := range own.LinkedTransactions {
					own.LinkedTransactions[i].Date = own.LinkedTransactions[i].Date.AddDate(0, 0, dateDiffDays)
				}
			}
		}

		if req.Description != nil && strings.TrimSpace(*req.Description) != "" {
			own.Description = *req.Description

			if !isLinkedTxEdit {
				for i := range own.LinkedTransactions {
					own.LinkedTransactions[i].Description = *req.Description
				}
			}
		}

		own.Tags = req.Tags
		for i := range own.LinkedTransactions {
			if own.LinkedTransactions[i].UserID == userID {
				own.LinkedTransactions[i].Tags = req.Tags
			}
		}

		wasNewTransaction := own.ID == 0
		if wasNewTransaction {
			created, err := s.transactionRepo.Create(ctx, own)
			if err != nil {
				return err
			}
			own.ID = created.ID
			own.LinkedTransactions = created.LinkedTransactions

		} else {
			// For a linked-tx edit, `own.LinkedTransactions` holds the SOURCE
			// transactions (entity.ToDomain merges LinkedTransactions and
			// SourceTransactions for the consumer). Persisting that back via
			// `Association("LinkedTransactions").Replace` would write reverse-
			// direction rows into the linked_transactions join table, which
			// surfaces as duplicated `linked_transactions` payloads on later
			// fetches (the secondary symptom flagged in #117). Clear it so the
			// partner's update only mutates row-level fields.
			linkedSnapshot := own.LinkedTransactions
			if data.isLinkedTxEdit {
				own.LinkedTransactions = nil
			}
			if err := s.transactionRepo.Update(ctx, own); err != nil {
				return err
			}
			if data.isLinkedTxEdit {
				own.LinkedTransactions = linkedSnapshot
			}
			// Re-fetch linked transactions if any were newly created (ID=0) during
			// this update so that syncSettlementsForTransaction gets valid IDs.
			hasNewLinkedTx := lo.ContainsBy(own.LinkedTransactions, func(lt domain.Transaction) bool {
				return lt.ID == 0
			})
			if hasNewLinkedTx {
				fetched, err := s.transactionRepo.SearchOne(ctx, domain.TransactionFilter{IDs: []int{own.ID}})
				if err != nil {
					return err
				}
				own.LinkedTransactions = fetched.LinkedTransactions
			}
		}

		if wasNewTransaction || s.shouldSyncSettlementsOnUpdate(data) {
			if err := s.syncSettlementsForTransaction(ctx, data.userID, data, own); err != nil {
				return err
			}
		}

	}

	if len(data.transactionIDsToRemove) > 0 {
		if err := s.transactionRepo.Delete(ctx, lo.Keys(data.transactionIDsToRemove)); err != nil {
			return err
		}
	}

	// When the partner side edits `amount` on their linked tx, only their own
	// row mutates — the original author's source transaction (and the author's
	// own linked legs, e.g. the from-side of a split) keeps the value the
	// author chose. Settlements derived from the source still need to reflect
	// the partner's new amount, so we recompute them on the source's behalf
	// using the freshly-persisted lt.Amount (#117).
	//
	// When the partner propagates the amount change across their recurrence
	// (issue #205), every affected installment on the partner's side adopts the
	// new amount, so the settlement on each matching author installment must be
	// recomputed too — not just the edited installment's source. Walk each
	// updated partner installment and recompute settlements for its source(s).
	if data.isLinkedTxEdit && req.Amount != nil && *req.Amount > 0 {
		if err := s.syncLinkedTxAmountPropagation(ctx, data); err != nil {
			return err
		}
	}

	if err := s.dbTransaction.Commit(ctx); err != nil {
		return err
	}

	// NOTIF-04: fire split_updated for partner-initiated edits that affect the
	// linked side (amount / split add / split remove). Cosmetic edits (D-02) and
	// self-edits (D-03) fire nothing — guarded inside the helper.
	// Pass context.Background() to make the post-commit boundary explicit: the
	// txCtx is spent after Commit and any future DB reads inside the helper must
	// not silently use the completed transaction.
	//nolint:contextcheck // intentional detached context for post-commit dispatch (NOTIF-06)
	s.maybeDispatchSplitUpdatedNotification(context.Background(), userID, sourceIDs, data)
	return nil
}

// resolveUpdateScenario detects whether the edit targets a shared-account
// transaction and computes the type-change scenario for the update, populating
// data.isSharedAccountEdit and data.scenario.
//
// Linked-tx edits and shared-account edits keep their 1:1 mirror in sync directly
// (amount-sync), so they are pinned to NOT_CHANGED — otherwise rebuildTransactions
// would misread the absent SplitSettings as a "removed split" and delete the
// partner's installments. The shared-account type flip (expense↔income) is applied
// later in rebuildTransactions via applySharedAccountTypeChange. Transfers are not
// allowed on shared accounts (mirrors the create-time rule), so a transfer type
// change is rejected explicitly instead of being silently dropped.
func (s *transactionService) resolveUpdateScenario(ctx context.Context, data *transactionUpdateData, previousTransaction *domain.Transaction) error {
	sharedConn, err := s.detectSharedAccountEdit(ctx, previousTransaction, data.isLinkedTxEdit, data.sourceIDs)
	if err != nil {
		return err
	}
	data.isSharedAccountEdit = sharedConn != nil
	if data.isSharedAccountEdit && !data.isLinkedTxEdit {
		sharedConn.SwapIfNeeded(data.userID)
		data.sharedAccountConnection = sharedConn
	}

	if data.isSharedAccountEdit && lo.FromPtr(data.req.TransactionType) == domain.TransactionTypeTransfer {
		return pkgErrors.ErrTransferNotAllowedOnSharedAccount
	}

	if data.isLinkedTxEdit || data.isSharedAccountEdit {
		data.scenario = updateChanges{
			Value:           NOT_CHANGED,
			SplitHasChanged: false,
			HadRecurrence:   previousTransaction.TransactionRecurrenceID != nil,
		}
		return nil
	}

	data.scenario, err = s.determineTypeUpdateScenario(ctx, data)
	return err
}

// detectSharedAccountEdit reports whether the edit targets a transaction created
// directly on a connection account — a 1:1 inverted mirror on the partner's
// connection account, with no settlement, whose source and mirror must always
// share the same amount. The discriminator is the SOURCE transaction's account:
// a split's source lives on a private account, a shared-account transaction's
// source on a connection account. Only worth checking when a mirror exists.
//
// It returns the source account's connection (nil when the edit is not a
// shared-account edit), oriented as stored — callers swap it as needed.
func (s *transactionService) detectSharedAccountEdit(ctx context.Context, previousTransaction *domain.Transaction, isLinkedTxEdit bool, sourceIDs []int) (*domain.UserConnection, error) {
	if !isLinkedTxEdit && len(previousTransaction.LinkedTransactions) == 0 {
		return nil, nil
	}

	sourceForDetection := previousTransaction
	if isLinkedTxEdit {
		src, err := s.transactionRepo.SearchOne(ctx, domain.TransactionFilter{IDs: []int{sourceIDs[0]}})
		if err != nil {
			return nil, err
		}
		sourceForDetection = src
	}

	sourceAccount, err := s.services.Account.GetByID(ctx, sourceForDetection.UserID, sourceForDetection.AccountID)
	if err != nil {
		return nil, err
	}
	return sourceAccount.UserConnection, nil
}

// syncSharedAccountMirrorAmount keeps the partner's 1:1 mirror equal in amount
// when the author edits a shared-account transaction. Splits intentionally
// differ (the private source holds the full amount, the mirror the share), so
// this is a no-op outside the shared-account author-edit case.
func (s *transactionService) syncSharedAccountMirrorAmount(data *transactionUpdateData, own *domain.Transaction, amount int64) {
	if !data.isSharedAccountEdit || data.isLinkedTxEdit {
		return
	}
	for i := range own.LinkedTransactions {
		own.LinkedTransactions[i].Amount = amount
	}
}

// syncLinkedTxAmountPropagation routes a partner-initiated amount edit to the
// correct author-side sync: shared-account 1:1 mirrors overwrite the source
// amount; splits recompute the source-derived settlement. Both honor propagation
// across the partner's recurrence.
func (s *transactionService) syncLinkedTxAmountPropagation(ctx context.Context, data *transactionUpdateData) error {
	if data.isSharedAccountEdit {
		return s.syncSharedAccountSourceAmounts(ctx, data)
	}
	return s.recomputeLinkedSettlements(ctx, data)
}

// syncSharedAccountSourceAmounts handles a partner-initiated amount edit on a
// shared-account 1:1 mirror: the author-side source carries no settlement, so it
// must itself adopt the partner's new amount. Mirrors recomputeLinkedSettlements'
// structure — resolve the distinct affected sources via the partner→source map
// built during fetch (#205), respecting propagation — but overwrites the source
// amount in bulk instead of recomputing settlements.
func (s *transactionService) syncSharedAccountSourceAmounts(ctx context.Context, data *transactionUpdateData) error {
	sourceIDSet := make(map[int]bool)
	for i := range data.transactions {
		own := data.transactions[i]
		if own == nil || own.ID == 0 {
			continue
		}
		if !s.shouldUpdateTransactionBasedOnPropagationSettings(own, data) {
			continue
		}
		if sourceID, ok := data.linkedSourceIDByPartnerID[own.ID]; ok {
			sourceIDSet[sourceID] = true
		}
	}
	if len(sourceIDSet) == 0 {
		return nil
	}
	return s.transactionRepo.UpdateAmountByIDs(ctx, lo.Keys(sourceIDSet), *data.req.Amount)
}

// recomputeLinkedSettlements recomputes the author-side settlement for every
// partner installment that the current linked-tx amount edit applied to. The
// partner's amount change does not cross to the author's source transaction, but
// the settlement derived from each source must follow the partner's new amount.
// With propagation, the edit lands on multiple installments, so each affected
// source is recomputed once (#117, extended for #205).
func (s *transactionService) recomputeLinkedSettlements(ctx context.Context, data *transactionUpdateData) error {
	// Resolve the distinct author-side sources whose partner installment the amount
	// edit actually applied to (respecting propagation) via the partner→source map
	// built during fetch — no per-installment lookups.
	sourceIDSet := make(map[int]bool)
	for i := range data.transactions {
		own := data.transactions[i]
		if own == nil || own.ID == 0 {
			continue
		}
		if !s.shouldUpdateTransactionBasedOnPropagationSettings(own, data) {
			continue
		}
		if sourceID, ok := data.linkedSourceIDByPartnerID[own.ID]; ok {
			sourceIDSet[sourceID] = true
		}
	}
	if len(sourceIDSet) == 0 {
		return nil
	}

	// Single bulk read of every affected source, performed AFTER the partner
	// installments were persisted, so their preloaded linked-tx amounts reflect
	// the edit.
	sources, err := s.transactionRepo.Search(ctx, domain.TransactionFilter{IDs: lo.Keys(sourceIDSet)})
	if err != nil {
		return pkgErrors.Internal("failed to fetch source transactions for settlement recompute", err)
	}
	for i := range sources {
		if err := s.syncSettlementsForTransaction(ctx, sources[i].UserID, data, sources[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s *transactionService) determineTypeUpdateScenario(ctx context.Context, data *transactionUpdateData) (updateChanges, error) {
	newType := lo.FromPtr(lo.CoalesceOrEmpty(data.req.TransactionType, &data.previousTransaction.Type))
	hadSplitSettings := len(data.previousTransaction.LinkedTransactions) > 0 && data.previousTransaction.Type != domain.TransactionTypeTransfer
	hasSplitSettings := len(data.req.SplitSettings) > 0

	checkIsTransferToSameUser := func(accountID, userID int) (bool, error) {
		conn, err := s.getConnectionFromDestinationAccountID(ctx, userID, accountID)
		if err != nil {
			return false, err
		}
		// If no connection found, the account is a regular private account → same-user transfer.
		// If a connection exists, it's a cross-user transfer.
		return conn == nil, nil
	}

	var scenario updateScenario

	switch data.previousTransaction.Type {
	case domain.TransactionTypeExpense:
		switch newType {
		case domain.TransactionTypeIncome:
			switch hasSplitSettings {
			case true:
				scenario = lo.Ternary(hadSplitSettings, EXPENSE_WITH_SPLIT_TO_INCOME_WITH_SPLIT, EXPENSE_WITHOUT_SPLIT_TO_INCOME_WITH_SPLIT)
			case false:
				scenario = lo.Ternary(hadSplitSettings, EXPENSE_WITH_SPLIT_TO_INCOME_WITHOUT_SPLIT, EXPENSE_WITHOUT_SPLIT_TO_INCOME_WITHOUT_SPLIT)
			}

		case domain.TransactionTypeTransfer:
			isTransferToSameUser, err := checkIsTransferToSameUser(*data.req.DestinationAccountID, data.userID)
			if err != nil {
				return updateChanges{}, err
			}

			switch hadSplitSettings {
			case true:
				scenario = lo.Ternary(isTransferToSameUser, EXPENSE_WITH_SPLIT_TO_TRANSFER_TO_SAME_USER, EXPENSE_WITH_SPLIT_TO_TRANSFER_TO_DIFFERENT_USER)
			case false:
				scenario = lo.Ternary(isTransferToSameUser, EXPENSE_WITHOUT_SPLIT_TO_TRANSFER_TO_SAME_USER, EXPENSE_WITHOUT_SPLIT_TO_TRANSFER_TO_DIFFERENT_USER)
			}

		case domain.TransactionTypeExpense:
			switch hasSplitSettings {
			case true:
				scenario = lo.Ternary(hadSplitSettings, EXPENSE_WITH_SPLIT_TO_EXPENSE_WITH_SPLIT, EXPENSE_WITHOUT_SPLIT_TO_EXPENSE_WITH_SPLIT)
			case false:
				scenario = lo.Ternary(hadSplitSettings, EXPENSE_WITH_SPLIT_TO_EXPENSE_WITHOUT_SPLIT, EXPENSE_WITHOUT_SPLIT_TO_EXPENSE_WITHOUT_SPLIT)
			}
		}

	case domain.TransactionTypeIncome:
		switch newType {
		case domain.TransactionTypeExpense:
			switch hasSplitSettings {
			case true:
				scenario = lo.Ternary(hadSplitSettings, INCOME_WITH_SPLIT_TO_EXPENSE_WITH_SPLIT, INCOME_WITHOUT_SPLIT_TO_EXPENSE_WITH_SPLIT)
			case false:
				scenario = lo.Ternary(hadSplitSettings, INCOME_WITH_SPLIT_TO_EXPENSE_WITHOUT_SPLIT, INCOME_WITHOUT_SPLIT_TO_EXPENSE_WITHOUT_SPLIT)
			}

		case domain.TransactionTypeTransfer:
			isTransferToSameUser, err := checkIsTransferToSameUser(*data.req.DestinationAccountID, data.userID)
			if err != nil {
				return updateChanges{}, err
			}

			switch hadSplitSettings {
			case true:
				scenario = lo.Ternary(isTransferToSameUser, INCOME_WITH_SPLIT_TO_TRANSFER_TO_SAME_USER, INCOME_WITH_SPLIT_TO_TRANSFER_TO_DIFFERENT_USER)
			case false:
				scenario = lo.Ternary(isTransferToSameUser, INCOME_WITHOUT_SPLIT_TO_TRANSFER_TO_SAME_USER, INCOME_WITHOUT_SPLIT_TO_TRANSFER_TO_DIFFERENT_USER)
			}

		case domain.TransactionTypeIncome:
			switch hasSplitSettings {
			case true:
				scenario = lo.Ternary(hadSplitSettings, INCOME_WITH_SPLIT_TO_INCOME_WITH_SPLIT, INCOME_WITHOUT_SPLIT_TO_INCOME_WITH_SPLIT)
			case false:
				scenario = lo.Ternary(hadSplitSettings, INCOME_WITH_SPLIT_TO_INCOME_WITHOUT_SPLIT, INCOME_WITHOUT_SPLIT_TO_INCOME_WITHOUT_SPLIT)
			}
		}

	case domain.TransactionTypeTransfer:
		switch newType {
		case domain.TransactionTypeExpense:
			switch hasSplitSettings {
			case true:
				scenario = TRANSFER_TO_EXPENSE_WITH_SPLIT
			case false:
				scenario = TRANSFER_TO_EXPENSE_WITHOUT_SPLIT
			}

		case domain.TransactionTypeIncome:
			switch hasSplitSettings {
			case true:
				scenario = TRANSFER_TO_INCOME_WITH_SPLIT
			case false:
				scenario = TRANSFER_TO_INCOME_WITHOUT_SPLIT
			}

		case domain.TransactionTypeTransfer:
			isTransferToSameUser, err := checkIsTransferToSameUser(*data.req.DestinationAccountID, data.userID)
			if err != nil {
				return updateChanges{}, err
			}

			// The previous transfer was cross-user if any linked transaction belongs to a different user.
			transferWasToSameUser := !lo.ContainsBy(data.previousTransaction.LinkedTransactions, func(lt domain.Transaction) bool {
				return lt.UserID != data.userID
			})

			switch isTransferToSameUser {
			case true:
				scenario = lo.Ternary(transferWasToSameUser, TRANSFER_SAME_USER_TO_SAME_USER, TRANSFER_DIFFERENT_USER_TO_SAME_USER)
			case false:
				scenario = lo.Ternary(transferWasToSameUser, TRANSFER_SAME_USER_TO_DIFFERENT_USER, TRANSFER_DIFFERENT_USER_TO_DIFFERENT_USER)
			}
		}
	}

	splitHasChanged := len(data.req.SplitSettings) != len(data.previousTransaction.LinkedTransactions)

	if len(data.req.SplitSettings) > 0 {
		err := s.injectUserConnectionsOnSplitSettings(ctx, data.userID, data.req.SplitSettings)
		if err != nil {
			return updateChanges{}, err
		}

		// se a quantidade de splits nao mudou, pode acontecer que uma conexao existente foi removida e uma nova foi adicionada
		if !splitHasChanged {
			userIDAccountIDMapPrevious := lo.Reduce(data.previousTransaction.LinkedTransactions, func(agg map[int]int, transaction domain.Transaction, _ int) map[int]int {
				agg[transaction.UserID] = transaction.AccountID
				return agg
			}, map[int]int{})

			userIDAccountIDMapCurrent := make(map[int]int)
			for _, splitSetting := range data.req.SplitSettings {
				if splitSetting.UserConnection == nil {
					continue
				}

				userIDAccountIDMapCurrent[splitSetting.UserConnection.ToUserID] = splitSetting.UserConnection.ToAccountID
			}

			for userID, prevAccountID := range userIDAccountIDMapPrevious {
				if currentAccountID, exist := userIDAccountIDMapCurrent[userID]; !exist || prevAccountID != currentAccountID {
					splitHasChanged = true
					break
				}
			}

		}
	}

	return updateChanges{
		Value:           scenario,
		SplitHasChanged: splitHasChanged,
		HadRecurrence:   data.previousTransaction.TransactionRecurrenceID != nil,
	}, nil
}

func (s *transactionService) normalizeInstallments(ctx context.Context, data *transactionUpdateData) error {
	// Linked-tx edits never restructure the recurrence (RecurrenceSettings is a
	// disallowed field for them). The partner's installments are gathered directly
	// in fetchRelatedLinkedTransactions, so the count-based add/remove logic must
	// not run here — otherwise a partner whose installments don't share a single
	// recurrence record (the create path mints one per installment) would get
	// stray stub installments created to "fill" the series (#205).
	if data.isLinkedTxEdit {
		return nil
	}

	if len(data.transactions) == 0 {
		return nil
	}

	// For propagation=current with an existing recurrence, the other installments were not
	// fetched and must not be touched — skip all normalization.
	if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrent &&
		data.scenario.HadRecurrence {
		return nil
	}

	r := data.transactions[0].TransactionRecurrence

	if r == nil && data.currentTransaction.TransactionRecurrenceID == nil {
		return nil
	}

	if r == nil {
		r = &domain.TransactionRecurrence{
			Installments: 0,
		}
	}

	// Determine the starting installment number to compute expected transaction count.
	// For offset installments (e.g., current_installment=4, total=12), the first
	// transaction has InstallmentNumber=4, and we expect 9 transactions (not 12).
	minInstallment := 1
	if data.transactions[0].InstallmentNumber != nil && *data.transactions[0].InstallmentNumber > 0 {
		minInstallment = *data.transactions[0].InstallmentNumber
	}
	expectedCount := r.Installments - minInstallment + 1
	if expectedCount < 0 {
		expectedCount = 0
	}

	for i := range data.transactions {

		if expectedCount >= i+1 {
			continue
		}

		// reduziu numero de parcelas, remove a transação e todas as parcelas associadas
		data.transactionIDsToRemove[data.transactions[i].ID] = true

		for j := range data.transactions[i].LinkedTransactions {
			data.transactionIDsToRemove[data.transactions[i].LinkedTransactions[j].ID] = true
		}

		data.transactions[i].LinkedTransactions = nil

	}

	existingCount := len(data.transactions)
	if expectedCount > existingCount {
		base := data.currentTransaction
		lastInstallment := minInstallment + existingCount - 1
		// Use the last existing transaction's date as the anchor for new installments,
		// so dates continue sequentially from where the series left off.
		lastExisting, ok := lo.Last(data.transactions)
		if !ok {
			applog.FromContext(ctx).With("abort_recurrence_normalize", "last_transaction_not_found")
			return nil
		}
		lastExistingDate := lastExisting.Date
		for i := existingCount; i < expectedCount; i++ {
			installmentNum := lastInstallment + (i - existingCount) + 1
			increment := i - existingCount + 1
			data.transactions = append(data.transactions, &domain.Transaction{
				ID:                      0,
				InstallmentNumber:       lo.ToPtr(installmentNum),
				Date:                    s.incrementInstallmentDate(lastExistingDate, r.Type, increment),
				UserID:                  base.UserID,
				OriginalUserID:          base.OriginalUserID,
				Type:                    base.Type,
				OperationType:           base.OperationType,
				AccountID:               base.AccountID,
				CategoryID:              base.CategoryID,
				Amount:                  base.Amount,
				Description:             base.Description,
				Tags:                    base.Tags,
				TransactionRecurrenceID: base.TransactionRecurrenceID,
				TransactionRecurrence:   base.TransactionRecurrence,
			})
		}
	}

	return nil
}

func (s *transactionService) rebuildTransactions(
	ctx context.Context,
	data *transactionUpdateData,
) error {

	var userIDAccountIDMap map[int]int
	if data.scenario.SplitHasChanged {
		userIDAccountIDMap = lo.Reduce(data.req.SplitSettings, func(agg map[int]int, splitSetting domain.SplitSettings, _ int) map[int]int {
			conn := splitSetting.UserConnection
			agg[conn.ToUserID] = conn.ToAccountID
			return agg
		}, make(map[int]int))
	}

	// cache of recurrences created for new linked users during AddedSplit
	linkedUserRecurrenceByUserID := make(map[int]*domain.TransactionRecurrence)

	for i := range data.transactions {
		if !s.shouldUpdateTransactionBasedOnPropagationSettings(data.transactions[i], data) {
			continue
		}

		baseAmount := data.transactions[i].Amount
		if data.req.Amount != nil {
			baseAmount = *data.req.Amount
		}

		if data.scenario.RemovedSplit() || data.scenario.WasTransfer() {
			for j := range data.transactions[i].LinkedTransactions {
				data.transactionIDsToRemove[data.transactions[i].LinkedTransactions[j].ID] = true
			}

			data.transactions[i].LinkedTransactions = nil
		}

		isNewInstallment := data.transactions[i].ID == 0

		// A shared-account transaction has no real split settings, so the split
		// branch below would either skip it or build a wrong (non-inverted) linked
		// tx. Installments added by the edit (standalone → recurrence, or a higher
		// installment count) still need the partner's inverted mirror, exactly like
		// the create path builds one for every installment.
		isNewSharedAccountInstallment := isNewInstallment && data.sharedAccountConnection != nil
		if isNewSharedAccountInstallment {
			if err := s.appendSharedAccountMirror(ctx, data, data.transactions[i], baseAmount, linkedUserRecurrenceByUserID); err != nil {
				return err
			}
		}

		if !isNewSharedAccountInstallment && (data.scenario.AddedSplit() || (isNewInstallment && len(data.req.SplitSettings) > 0)) {
			for j := range data.req.SplitSettings {
				splitSetting := data.req.SplitSettings[j]
				if splitSetting.UserConnection == nil {
					return pkgErrors.ErrSplitSettingInvalidConnectionID(j)
				}

				conn := splitSetting.UserConnection
				amount := s.calculateAmount(baseAmount, splitSetting)

				lt := domain.Transaction{
					ID:                0,
					Date:              adjustLinkedTransactionDay(data.transactions[i].Date, conn.ToLinkedTransactionDayOfMonth),
					Description:       data.transactions[i].Description,
					UserID:            conn.ToUserID,
					OriginalUserID:    &data.userID,
					Type:              data.transactions[i].Type,
					OperationType:     data.transactions[i].OperationType,
					AccountID:         conn.ToAccountID,
					CategoryID:        nil,
					Amount:            amount,
					Tags:              []domain.Tag{},
					InstallmentNumber: data.transactions[i].InstallmentNumber,
				}

				// if the parent has a recurrence, create one for the linked user too
				if data.transactions[i].TransactionRecurrenceID != nil && data.transactions[i].TransactionRecurrence != nil {
					r, ok := linkedUserRecurrenceByUserID[conn.ToUserID]
					if !ok {
						parentR := data.transactions[i].TransactionRecurrence
						created, err := s.transactionRecurRepo.Create(ctx, &domain.TransactionRecurrence{
							UserID:       conn.ToUserID,
							Type:         parentR.Type,
							Installments: parentR.Installments,
						})
						if err != nil {
							return err
						}
						linkedUserRecurrenceByUserID[conn.ToUserID] = created
						r = created
					}
					lt.TransactionRecurrenceID = &r.ID
					lt.TransactionRecurrence = r
				}

				data.transactions[i].LinkedTransactions = append(data.transactions[i].LinkedTransactions, lt)
			}
		} else if data.req.Amount != nil && len(data.req.SplitSettings) > 0 && !data.scenario.SplitHasChanged && !data.scenario.TypeChangedToTransfer() && !data.scenario.RemainedTransfer() {
			// Amount changed but split connections are unchanged: recalculate linked transaction amounts.
			toAccountByUserID := make(map[int]domain.SplitSettings, len(data.req.SplitSettings))
			for _, ss := range data.req.SplitSettings {
				if ss.UserConnection != nil {
					toAccountByUserID[ss.UserConnection.ToUserID] = ss
				}
			}
			for j := range data.transactions[i].LinkedTransactions {
				lt := &data.transactions[i].LinkedTransactions[j]
				if ss, ok := toAccountByUserID[lt.UserID]; ok {
					lt.Amount = s.calculateAmount(baseAmount, ss)
				}
			}
		} else if data.scenario.SplitHasChanged && !data.scenario.TypeChangedToTransfer() && !data.scenario.RemainedTransfer() {
			linkedTransactions := make([]domain.Transaction, 0, len(userIDAccountIDMap))
			transactionsByUserIDMap := make(map[int]*domain.Transaction, len(data.transactions[i].LinkedTransactions))

			// remove as transactions que foram removidas e atualiza as que continuam existindo
			for j := range data.transactions[i].LinkedTransactions {
				if accountID, exist := userIDAccountIDMap[data.transactions[i].LinkedTransactions[j].UserID]; !exist {
					data.transactionIDsToRemove[data.transactions[i].LinkedTransactions[j].ID] = true
					continue
				} else if accountID != data.transactions[i].LinkedTransactions[j].AccountID {
					data.transactions[i].LinkedTransactions[j].AccountID = accountID
				}

				linkedTransactions = append(linkedTransactions, data.transactions[i].LinkedTransactions[j])

				if _, exist := transactionsByUserIDMap[data.transactions[i].LinkedTransactions[j].UserID]; !exist {
					transactionsByUserIDMap[data.transactions[i].LinkedTransactions[j].UserID] = &data.transactions[i].LinkedTransactions[j]
				}
			}

			for _, splitSetting := range data.req.SplitSettings {
				if splitSetting.UserConnection == nil {
					return pkgErrors.ErrSplitSettingInvalidConnectionID(i)
				}

				conn := splitSetting.UserConnection

				amount := s.calculateAmount(baseAmount, splitSetting)

				t, found := transactionsByUserIDMap[conn.ToUserID]
				if found {
					t.Amount = amount
					continue
				}

				data.transactions[i].LinkedTransactions = append(data.transactions[i].LinkedTransactions, domain.Transaction{
					ID:             0,
					Date:           adjustLinkedTransactionDay(data.transactions[i].Date, conn.ToLinkedTransactionDayOfMonth),
					Description:    data.transactions[i].Description,
					UserID:         conn.ToUserID,
					OriginalUserID: &data.userID,
					Type:           data.transactions[i].Type,
					OperationType:  data.transactions[i].OperationType,
					AccountID:      conn.ToAccountID,
					CategoryID:     nil,
					Amount:         amount,
					Tags:           []domain.Tag{},
					CreatedAt:      nil,
					UpdatedAt:      nil,
				})
			}

		}

		if data.scenario.TypeChangedToTransfer() || data.scenario.RemainedTransfer() {
			if err := s.rebuildTransferLinkedTransactions(ctx, data.transactions[i], data, baseAmount); err != nil {
				return err
			}
		} else if data.scenario.TypeChanged() {
			data.transactions[i].SetType(*data.req.TransactionType)

			for j := range data.transactions[i].LinkedTransactions {
				data.transactions[i].LinkedTransactions[j].SetType(*data.req.TransactionType)
			}
		} else if data.isSharedAccountEdit {
			s.applySharedAccountTypeChange(data, data.transactions[i])
		}
	}

	return nil
}

// appendSharedAccountMirror adds the partner's 1:1 inverted mirror to an
// installment that an author-initiated shared-account edit is creating. It
// mirrors injectLinkedTransactions' shared-account branch in
// transaction_create.go: same amount, inverted type/operation, on the partner's
// connection account, honoring the partner's linked-transaction day of month.
//
// The mirror joins the partner's recurrence: the one already attached to a
// sibling installment's mirror (set by handlerRecurrenceUpdate) when there is
// one, otherwise a single recurrence created once per partner and cached.
func (s *transactionService) appendSharedAccountMirror(
	ctx context.Context,
	data *transactionUpdateData,
	installment *domain.Transaction,
	amount int64,
	recurrenceByUserID map[int]*domain.TransactionRecurrence,
) error {
	mirror, err := s.buildSharedAccountMirror(ctx, data, installment, amount, recurrenceByUserID)
	if err != nil {
		return err
	}
	installment.LinkedTransactions = append(installment.LinkedTransactions, mirror)
	return nil
}

func (s *transactionService) buildSharedAccountMirror(
	ctx context.Context,
	data *transactionUpdateData,
	installment *domain.Transaction,
	amount int64,
	recurrenceByUserID map[int]*domain.TransactionRecurrence,
) (domain.Transaction, error) {
	conn := data.sharedAccountConnection

	mirror := domain.Transaction{
		ID:                0,
		InstallmentNumber: installment.InstallmentNumber,
		Date:              adjustLinkedTransactionDay(installment.Date, conn.ToLinkedTransactionDayOfMonth),
		Description:       installment.Description,
		UserID:            conn.ToUserID,
		OriginalUserID:    &data.userID,
		Type:              installment.Type.Invert(),
		OperationType:     installment.OperationType.Invert(),
		AccountID:         conn.ToAccountID,
		CategoryID:        nil,
		Amount:            amount,
		Tags:              []domain.Tag{},
	}

	if installment.TransactionRecurrenceID == nil || installment.TransactionRecurrence == nil {
		return mirror, nil
	}

	r, ok := recurrenceByUserID[conn.ToUserID]
	if !ok {
		r = s.findPartnerMirrorRecurrence(data, conn.ToUserID)
	}
	if r == nil {
		parentR := installment.TransactionRecurrence
		created, err := s.transactionRecurRepo.Create(ctx, &domain.TransactionRecurrence{
			UserID:       conn.ToUserID,
			Type:         parentR.Type,
			Installments: parentR.Installments,
		})
		if err != nil {
			return domain.Transaction{}, err
		}
		r = created
	}
	recurrenceByUserID[conn.ToUserID] = r

	mirror.TransactionRecurrenceID = &r.ID
	mirror.TransactionRecurrence = r

	return mirror, nil
}

// findPartnerMirrorRecurrence returns the recurrence already attached to the
// partner's mirror of one of the edit's existing installments, so new mirrors
// join the same series instead of starting a new one.
func (s *transactionService) findPartnerMirrorRecurrence(data *transactionUpdateData, partnerUserID int) *domain.TransactionRecurrence {
	for _, t := range data.transactions {
		for j := range t.LinkedTransactions {
			lt := &t.LinkedTransactions[j]
			if lt.UserID != partnerUserID || lt.TransactionRecurrenceID == nil {
				continue
			}
			if lt.TransactionRecurrence != nil {
				return lt.TransactionRecurrence
			}
			return &domain.TransactionRecurrence{ID: *lt.TransactionRecurrenceID, UserID: partnerUserID}
		}
	}
	return nil
}

// applySharedAccountTypeChange flips the transaction type on an author-initiated
// shared-account edit. A shared-account transaction and its partner mirror form a
// 1:1 inverted pair (expense on one side ↔ income on the other), so changing the
// author's type must set the source to the new type and the mirror to the inverted
// type. The scenario machinery is bypassed for shared-account edits (forced to
// NOT_CHANGED in Update to preserve amount-sync and avoid deleting the mirror), so
// the flip is applied directly here. Transfers are rejected upstream, so only
// expense↔income is handled; a linked-side (partner) edit never changes type.
func (s *transactionService) applySharedAccountTypeChange(data *transactionUpdateData, tx *domain.Transaction) {
	if data.isLinkedTxEdit || data.req.TransactionType == nil {
		return
	}
	newType := *data.req.TransactionType
	if newType == tx.Type || newType == domain.TransactionTypeTransfer {
		return
	}
	tx.SetType(newType)
	for j := range tx.LinkedTransactions {
		tx.LinkedTransactions[j].SetType(newType.Invert())
	}
}

func (s *transactionService) rebuildTransferLinkedTransactions(
	ctx context.Context,
	tx *domain.Transaction,
	data *transactionUpdateData,
	baseAmount int64,
) error {
	// Remove all existing linked transactions. For TypeChangedToTransfer these are
	// split-linked txs; for RemainedTransfer these are the old credit/debit txs that
	// must be replaced by the new ones built below.
	for j := range tx.LinkedTransactions {
		if tx.LinkedTransactions[j].ID > 0 {
			data.transactionIDsToRemove[tx.LinkedTransactions[j].ID] = true
		}
	}

	tx.Type = domain.TransactionTypeTransfer
	tx.OperationType = domain.OperationTypeDebit
	tx.CategoryID = nil
	tx.AccountID = lo.FromPtr(lo.CoalesceOrEmpty(data.req.AccountID, &tx.AccountID))
	tx.Amount = baseAmount

	accountID := *data.req.DestinationAccountID

	if data.scenario.IsTransferToSameUser() {
		tx.LinkedTransactions = []domain.Transaction{
			{
				ID:                      0,
				InstallmentNumber:       tx.InstallmentNumber,
				Date:                    tx.Date,
				Description:             tx.Description,
				UserID:                  tx.UserID,
				OriginalUserID:          tx.OriginalUserID,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               accountID,
				CategoryID:              nil,
				Amount:                  baseAmount,
				Tags:                    tx.Tags,
				TransactionRecurrenceID: tx.TransactionRecurrenceID,
			},
		}
		return nil
	}

	c, err := s.getConnectionFromDestinationAccountID(ctx, data.userID, accountID)
	if err != nil {
		return err
	}

	c.SwapIfNeeded(data.userID)

	// Cross-user transfer: create both the fromTx (author's credit on shared account)
	// and the toTx (receiver's credit on their shared account), matching the creation
	// logic in injectLinkedTransactions.
	fromTx := domain.Transaction{
		ID:                      0,
		InstallmentNumber:       tx.InstallmentNumber,
		Date:                    tx.Date,
		Description:             tx.Description,
		UserID:                  c.FromUserID,
		OriginalUserID:          tx.OriginalUserID,
		Type:                    domain.TransactionTypeTransfer,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               c.FromAccountID,
		CategoryID:              nil,
		Amount:                  baseAmount,
		Tags:                    []domain.Tag{},
		TransactionRecurrenceID: tx.TransactionRecurrenceID,
	}

	toTx := domain.Transaction{
		ID:                0,
		InstallmentNumber: tx.InstallmentNumber,
		Date:              tx.Date,
		Description:       tx.Description,
		UserID:            c.ToUserID,
		OriginalUserID:    tx.OriginalUserID,
		Type:              domain.TransactionTypeTransfer,
		OperationType:     domain.OperationTypeCredit,
		AccountID:         c.ToAccountID,
		CategoryID:        nil,
		Amount:            baseAmount,
		Tags:              []domain.Tag{},
	}

	// Propagate recurrence to the toTx: reuse the cached recurrence for the toUser
	// or create a new one (once), matching the creation logic in injectLinkedTransactions.
	if tx.TransactionRecurrenceID != nil && tx.TransactionRecurrence != nil {
		if data.transferToUserRecurrence == nil {
			r, err := s.transactionRecurRepo.Create(ctx, &domain.TransactionRecurrence{
				UserID:       c.ToUserID,
				Type:         tx.TransactionRecurrence.Type,
				Installments: tx.TransactionRecurrence.Installments,
			})
			if err != nil {
				return err
			}
			data.transferToUserRecurrence = r
		}
		toTx.TransactionRecurrenceID = &data.transferToUserRecurrence.ID
		toTx.InstallmentNumber = tx.InstallmentNumber
	}

	tx.LinkedTransactions = []domain.Transaction{fromTx, toTx}
	return nil
}

// shouldSyncSettlementsOnUpdate reports whether an existing transaction's
// settlements may have been invalidated by the current update request.
// Settlements only depend on `amount`, `account_id`, split membership, and
// transaction type — pure category/date/description edits leave settlements
// untouched, so we skip the delete+recreate that would otherwise churn IDs and
// (for non-original linked-tx edits) create stray settlements (#117).
//
// Linked-tx edits never recompute settlements via `own`: the partner's tx is
// not a valid `SourceTransactionID` key. Amount-driven recomputes are handled
// on the source transaction after propagation in `Update`.
func (s *transactionService) shouldSyncSettlementsOnUpdate(data *transactionUpdateData) bool {
	if data.isLinkedTxEdit {
		return false
	}

	req := data.req
	if req.Amount != nil {
		return true
	}
	if lo.FromPtr(req.AccountID) > 0 {
		return true
	}
	if data.scenario.SplitHasChanged {
		return true
	}
	if data.scenario.TypeChanged() {
		return true
	}
	// A custom settlement date on any split shifts the affected settlements
	// even when the split membership itself is unchanged.
	for _, ss := range req.SplitSettings {
		if ss.Date != nil {
			return true
		}
	}
	return false
}

func (s *transactionService) deleteSettlementsForSource(ctx context.Context, sourceTransactionID int) error {
	existing, err := s.services.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{sourceTransactionID},
	})
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		return nil
	}
	ids := make([]int, len(existing))
	for i, st := range existing {
		ids[i] = st.ID
	}
	return s.services.Settlement.Delete(ctx, ids)
}

func (s *transactionService) syncSettlementsForTransaction(ctx context.Context, userID int, data *transactionUpdateData, own *domain.Transaction) error {
	if own.Type.IsTransfer() || len(own.LinkedTransactions) == 0 {
		return s.deleteSettlementsForSource(ctx, own.ID)
	}

	// Shared (connection) account expenses/incomes mirror to the partner via a
	// linked transaction but never produce a settlement — the same guard exists
	// in Create at transaction_create.go:252. Without this short-circuit, editing
	// a shared-account transaction would treat the partner's mirrored row as a
	// split partner and create a stray settlement.
	//
	// We deliberately do NOT clean up any pre-existing settlements here: a
	// settlement may carry a user-customized date, and silently deleting it on
	// an unrelated edit (amount/description) would destroy that data. The
	// shared-account invariant means none should exist in the first place; if
	// one does, leave it alone.
	account, err := s.services.Account.GetByID(ctx, userID, own.AccountID)
	if err != nil {
		return err
	}
	if account.UserConnection != nil {
		return nil
	}

	settlementType := domain.SettlementTypeCredit
	if own.Type == domain.TransactionTypeIncome {
		settlementType = domain.SettlementTypeDebit
	}

	existing, err := s.services.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{own.ID},
	})
	if err != nil {
		return err
	}
	// Existing settlements indexed by parent (linked) transaction id so we can
	// match each one to a current LinkedTransaction and update it in place.
	// Tearing down and recreating churns settlement IDs, which breaks concurrent
	// callers — e.g. a bulk action that targets settlement.ID at the same time
	// the source transaction is being updated would get a not-found because
	// the recreated settlement has a fresh ID.
	existingByParentID := make(map[int]*domain.Settlement, len(existing))
	for _, s := range existing {
		existingByParentID[s.ParentTransactionID] = s
	}

	// Map counterpart's connection account ID → author's connection account ID.
	// lt.AccountID is set to connection.ToAccountID in injectLinkedTransactions/rebuildTransactions.
	// Only consider linked transactions belonging to other users (skip same-user from-side).
	connAccountByToAccount := make(map[int]int, len(own.LinkedTransactions))
	if len(own.LinkedTransactions) > 0 {
		var toAccountIDs []int
		for _, lt := range own.LinkedTransactions {
			if lt.UserID != userID {
				toAccountIDs = append(toAccountIDs, lt.AccountID)
			}
		}
		conns, err := s.services.UserConnection.Search(ctx, domain.UserConnectionSearchOptions{
			AccountIDs: toAccountIDs,
		})
		if err != nil {
			return err
		}
		for _, conn := range conns {
			conn.SwapIfNeeded(userID)
			connAccountByToAccount[conn.ToAccountID] = conn.FromAccountID
		}
	}

	// Map of ToAccountID → custom settlement date diff taken from the update request's
	// split_settings. The user's date input is the intended settlement date for the
	// EDITED installment (data.currentTransaction, whose Date already reflects any
	// requested date change). For every other affected installment in the recurrence
	// we shift its own date by the same diff so the offset between the installment
	// date and the settlement date stays consistent.
	requestedDateDiffByToAccount := make(map[int]time.Duration, len(data.req.SplitSettings))
	for _, ss := range data.req.SplitSettings {
		if ss.UserConnection == nil || ss.Date == nil {
			continue
		}
		conn := *ss.UserConnection
		conn.SwapIfNeeded(userID)
		requestedDateDiffByToAccount[conn.ToAccountID] = ss.Date.Time.Sub(data.currentTransaction.Date)
	}

	keptParentIDs := make(map[int]bool, len(own.LinkedTransactions))

	for _, lt := range own.LinkedTransactions {
		// Skip linked transactions belonging to the same user (e.g. the from-side
		// of a split on the author's connection account). Settlements only track
		// debts between different users.
		if lt.UserID == userID {
			continue
		}

		accountID := own.AccountID
		if connAccount, ok := connAccountByToAccount[lt.AccountID]; ok {
			accountID = connAccount
		}

		if existingSettlement, ok := existingByParentID[lt.ID]; ok {
			// In-place update: preserve the settlement ID. Date precedence is
			// explicit request override (own.Date + diff) > existing record's
			// date — the source transaction's date never overwrites a settlement
			// that already exists, which keeps any previously customized date
			// sticky when the request didn't override it.
			settlementDate := existingSettlement.Date
			if diff, ok := requestedDateDiffByToAccount[lt.AccountID]; ok {
				settlementDate = own.Date.Add(diff)
			}

			existingSettlement.Amount = lt.Amount
			existingSettlement.Type = settlementType
			existingSettlement.AccountID = accountID
			existingSettlement.Date = settlementDate

			if err := s.services.Settlement.Update(ctx, existingSettlement); err != nil {
				return err
			}
			keptParentIDs[lt.ID] = true
			continue
		}

		// New settlement (newly added split). Date precedence: explicit request
		// override (own.Date + diff) > source transaction's current date.
		settlementDate := own.Date
		if diff, ok := requestedDateDiffByToAccount[lt.AccountID]; ok {
			settlementDate = own.Date.Add(diff)
		}

		_, err := s.services.Settlement.Create(ctx, &domain.Settlement{
			UserID:              userID,
			Amount:              lt.Amount,
			Type:                settlementType,
			AccountID:           accountID,
			SourceTransactionID: own.ID,
			ParentTransactionID: lt.ID,
			Date:                settlementDate,
		})
		if err != nil {
			return err
		}
	}

	// Delete only orphans — settlements whose parent linked transaction is no
	// longer present (split removed, connection swapped, etc.).
	orphanIDs := make([]int, 0)
	for parentID, st := range existingByParentID {
		if !keptParentIDs[parentID] {
			orphanIDs = append(orphanIDs, st.ID)
		}
	}
	if len(orphanIDs) > 0 {
		if err := s.services.Settlement.Delete(ctx, orphanIDs); err != nil {
			return err
		}
	}

	return nil
}

func (s *transactionService) shouldUpdateTransactionBasedOnPropagationSettings(t *domain.Transaction, data *transactionUpdateData) bool {
	// se a transação é nova, atualiza ela
	if t.ID == 0 {
		return true
	}

	if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrent && t.ID != data.currentTransaction.ID {
		return false
	} else if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrentAndFuture &&
		t.ID != data.currentTransaction.ID &&
		!t.Date.After(data.currentTransaction.Date) {
		return false
	}

	return true
}

func (s *transactionService) handlerRecurrenceUpdate(
	ctx context.Context,
	data *transactionUpdateData,
) error {
	// RecurrenceSettings is a disallowed field for linked transaction edits, so a
	// missing value here must not be interpreted as "remove the recurrence".
	if data.isLinkedTxEdit {
		return nil
	}

	if data.req.RecurrenceSettings == nil && data.previousTransaction.TransactionRecurrenceID == nil {
		return nil
	}

	if data.req.RecurrenceSettings == nil && data.previousTransaction.TransactionRecurrenceID != nil {
		// propagation=current: only detach the current transaction from the recurrence.
		// The recurrence record itself must be preserved because other installments still reference it.
		if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrent {
			data.currentTransaction.TransactionRecurrenceID = nil
			data.currentTransaction.TransactionRecurrence = nil
			return nil
		}

		recurrenceIDs := []int{}
		for i := range data.transactions {
			if data.transactions[i].TransactionRecurrenceID == nil {
				continue
			}

			recurrenceIDs = append(recurrenceIDs, *data.transactions[i].TransactionRecurrenceID)

			for j := range data.transactions[i].LinkedTransactions {
				if data.transactions[i].LinkedTransactions[j].TransactionRecurrenceID == nil {
					continue
				}

				recurrenceIDs = append(recurrenceIDs, *data.transactions[i].LinkedTransactions[j].TransactionRecurrenceID)
			}

			// mark all installments except the one being updated for removal
			if data.transactions[i].ID != data.previousTransaction.ID {
				data.transactionIDsToRemove[data.transactions[i].ID] = true
				for j := range data.transactions[i].LinkedTransactions {
					data.transactionIDsToRemove[data.transactions[i].LinkedTransactions[j].ID] = true
				}
				data.transactions[i].LinkedTransactions = nil
			} else {
				// clear recurrence from the current transaction
				data.transactions[i].TransactionRecurrenceID = nil
				data.transactions[i].TransactionRecurrence = nil
			}
		}

		// keep only the current transaction in data.transactions
		data.transactions = lo.Filter(data.transactions, func(t *domain.Transaction, _ int) bool {
			return t.ID == data.previousTransaction.ID
		})

		// propagation=current_and_future: past installments (not fetched) still reference the recurrence
		// record, so we must not delete it.
		hasPastInstallments := data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrentAndFuture &&
			lo.FromPtr(data.previousTransaction.InstallmentNumber) > 1

		if !hasPastInstallments {
			if err := s.transactionRecurRepo.Delete(ctx, recurrenceIDs); err != nil {
				return err
			}
		}

		return nil
	}

	// For propagation=current with an existing recurrence, the recurrence is shared with
	// other installments — we must not modify or recreate it. normalizeInstallments will
	// also be skipped so no new stubs are created.
	if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrent &&
		data.scenario.HadRecurrence {
		return nil
	}

	if rErrs := s.validateRecurrenceSettings(data.req.RecurrenceSettings); len(rErrs) > 0 {
		return pkgErrors.ServiceErrors(rErrs)
	}

	// For propagation=current_and_future when past installments exist, the old recurrence
	// must be shrunk to cover only the past installments, and a new recurrence must be
	// created for the current+future batch — but only when the recurrence itself actually
	// changed. Edits that leave Type and TotalInstallments untouched (e.g. split-only,
	// description-only) must keep the original recurrence and preserve installment numbers.
	hasPastInstallments := data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrentAndFuture &&
		lo.FromPtr(data.previousTransaction.InstallmentNumber) > 1

	previousRecurrence := data.previousTransaction.TransactionRecurrence
	recurrenceSettingsChanged := previousRecurrence == nil ||
		data.req.RecurrenceSettings.Type != previousRecurrence.Type ||
		data.req.RecurrenceSettings.TotalInstallments != previousRecurrence.Installments

	shouldSplitRecurrence := hasPastInstallments && recurrenceSettingsChanged

	if shouldSplitRecurrence && data.previousTransaction.TransactionRecurrenceID != nil {
		oldRecurrence := data.previousTransaction.TransactionRecurrence
		oldRecurrence.Installments = lo.FromPtr(data.previousTransaction.InstallmentNumber) - 1
		if err := s.transactionRecurRepo.Update(ctx, oldRecurrence); err != nil {
			return err
		}

		// Clear recurrenceID so upsertRecurrence creates a fresh recurrence for this batch
		for i := range data.transactions {
			data.transactions[i].TransactionRecurrenceID = nil
			for j := range data.transactions[i].LinkedTransactions {
				data.transactions[i].LinkedTransactions[j].TransactionRecurrenceID = nil
			}
		}
	}

	recurrenceByUserID := make(map[int]domain.TransactionRecurrence)

	upsertRecurrence := func(userID int, t domain.Transaction) (domain.TransactionRecurrence, error) {
		if r, ok := recurrenceByUserID[userID]; ok {
			return r, nil
		}

		// CurrentInstallment is only used when converting a standalone transaction
		// to a recurrence (sets the starting offset). When the transaction already
		// had a recurrence, existing installment numbers are preserved.
		recurrence := domain.RecurrenceFromSettings(*data.req.RecurrenceSettings, userID)
		if t.TransactionRecurrenceID != nil {
			recurrence.ID = *t.TransactionRecurrenceID

			err := s.transactionRecurRepo.Update(ctx, recurrence)
			if err != nil {
				return domain.TransactionRecurrence{}, err
			}

			recurrenceByUserID[userID] = *recurrence

			return *recurrence, nil
		}

		r, err := s.transactionRecurRepo.Create(ctx, recurrence)
		if err != nil {
			return domain.TransactionRecurrence{}, err
		}

		recurrenceByUserID[userID] = *r

		return *r, nil
	}

	r, err := upsertRecurrence(data.userID, *data.currentTransaction)
	if err != nil {
		return err
	}

	for i := range data.transactions {
		data.transactions[i].TransactionRecurrence = &r
		data.transactions[i].TransactionRecurrenceID = &r.ID

		if data.scenario.HadRecurrence && !shouldSplitRecurrence {
			// Preserve existing installment numbers — either propagation!=current_and_future
			// (numbers already correct from creation) or current_and_future where the
			// recurrence itself is untouched (split-only, description-only, etc.).
		} else if !data.scenario.HadRecurrence {
			// Standalone → recurrence: number from CurrentInstallment.
			startFrom := data.req.RecurrenceSettings.CurrentInstallment
			data.transactions[i].InstallmentNumber = lo.ToPtr(startFrom + i)
		} else {
			// current_and_future with past installments AND the recurrence itself changed
			// (new type or new total): fresh recurrence, renumber from 1.
			data.transactions[i].InstallmentNumber = lo.ToPtr(i + 1)
		}

		for j := range data.transactions[i].LinkedTransactions {
			rlt, err := upsertRecurrence(data.transactions[i].LinkedTransactions[j].UserID, data.transactions[i].LinkedTransactions[j])
			if err != nil {
				return err
			}

			data.transactions[i].LinkedTransactions[j].TransactionRecurrence = &rlt
			data.transactions[i].LinkedTransactions[j].TransactionRecurrenceID = &rlt.ID
			data.transactions[i].LinkedTransactions[j].InstallmentNumber = data.transactions[i].InstallmentNumber
		}
	}

	return nil
}

func (s *transactionService) fetchRelatedTransactions(
	ctx context.Context,
	data *transactionUpdateData) error {

	// Linked-tx edits gather siblings by walking the author's recurrence, since
	// the partner's installments don't share a single recurrence id (#205).
	if data.isLinkedTxEdit {
		return s.fetchRelatedLinkedTransactions(ctx, data)
	}

	// Seed the list with the MUTABLE clone (currentTransaction); the pristine
	// previousTransaction is never placed in data.transactions so the update loop
	// cannot mutate the before-snapshot. The remaining read-only filters below use
	// previousTransaction since both hold identical values at this point (before any
	// mutation) and it documents that we are keying off the original installment.
	transactions := []*domain.Transaction{data.currentTransaction}
	hasInstallments := data.previousTransaction.TransactionRecurrenceID != nil && data.previousTransaction.InstallmentNumber != nil

	// propagation current atualiza somente a transação atual e linked transactions
	shouldUpdateInstallments := hasInstallments && data.req.PropagationSettings != domain.TransactionPropagationSettingsCurrent

	if shouldUpdateInstallments {
		var installmentNumberFilter *domain.ComparableSearch[int]
		switch data.req.PropagationSettings {
		case domain.TransactionPropagationSettingsAll:
			installmentNumberFilter = &domain.ComparableSearch[int]{
				GreaterThanOrEqual: lo.ToPtr(1),
			}
		case domain.TransactionPropagationSettingsCurrentAndFuture:
			installmentNumberFilter = &domain.ComparableSearch[int]{
				GreaterThanOrEqual: lo.ToPtr(lo.FromPtr(data.previousTransaction.InstallmentNumber) + 1),
			}
		}

		idsNotIn := []int{data.previousTransaction.ID}

		// Fetch remaining installments on the same account. The AccountIDs filter
		// prevents picking up fromTx children of cross-user transfers that share
		// the author's recurrence ID but live on the shared account.
		recurrenceTransactions, err := s.transactionRepo.Search(ctx, domain.TransactionFilter{
			RecurrenceIDs:     []int{*data.previousTransaction.TransactionRecurrenceID},
			AccountIDs:        []int{data.previousTransaction.AccountID},
			InstallmentNumber: installmentNumberFilter,
			IDsNotIn:          idsNotIn,
		})
		if err != nil {
			return pkgErrors.Internal("failed to get recurrence transactions", err)
		}

		transactions = append(transactions, recurrenceTransactions...)
	}

	if hasInstallments {
		slices.SortFunc(transactions, func(a, b *domain.Transaction) int {
			return lo.FromPtr(a.InstallmentNumber) - lo.FromPtr(b.InstallmentNumber)
		})
	}

	data.transactions = append(data.transactions, transactions...)

	return nil
}

// fetchRelatedLinkedTransactions populates data.transactions for a partner
// (to_user) edit of their linked transaction. The edited row is always included;
// when propagation is not "current" and the row is part of a recurrence, the
// partner's sibling installments are gathered too.
//
// The partner's linked installments each carry their OWN recurrence record (the
// create path mints one per installment), so they cannot be collected by
// recurrence id the way author-side installments are. Instead we walk the
// AUTHOR's recurrence with a single query that preloads the linked transactions,
// then filter the partner-side mirrors in memory — no per-installment queries.
// This works for both legacy and newly created data (#205).
func (s *transactionService) fetchRelatedLinkedTransactions(ctx context.Context, data *transactionUpdateData) error {
	// Seed the edited row with the MUTABLE clone; the pristine previousTransaction is
	// never placed in data.transactions. Both hold identical values here (pre-loop),
	// so the id/recurrence/account reads below are equivalent.
	edited := data.currentTransaction
	data.transactions = append(data.transactions, edited)
	data.linkedSourceIDByPartnerID = make(map[int]int)

	// The edited row's source is already known (computed once in Update); record it
	// so settlements can be recomputed without re-querying.
	if len(data.sourceIDs) > 0 {
		data.linkedSourceIDByPartnerID[edited.ID] = data.sourceIDs[0]
	}

	if data.req.PropagationSettings == domain.TransactionPropagationSettingsCurrent {
		return nil
	}
	if edited.TransactionRecurrenceID == nil || edited.InstallmentNumber == nil || len(data.sourceIDs) == 0 {
		return nil
	}

	// One query to learn the author recurrence + account from the edited row's source.
	sourceTx, err := s.transactionRepo.SearchOne(ctx, domain.TransactionFilter{IDs: []int{data.sourceIDs[0]}})
	if err != nil {
		return pkgErrors.Internal("failed to fetch source transaction for linked propagation", err)
	}
	if sourceTx == nil || sourceTx.TransactionRecurrenceID == nil {
		return nil
	}

	// One query for every author installment in the recurrence, with their linked
	// transactions preloaded; the partner-side mirrors are filtered in memory.
	authorInstallments, err := s.transactionRepo.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{*sourceTx.TransactionRecurrenceID},
		AccountIDs:    []int{sourceTx.AccountID},
	})
	if err != nil {
		return pkgErrors.Internal("failed to fetch author installments for linked propagation", err)
	}

	seen := map[int]bool{edited.ID: true}
	for ai := range authorInstallments {
		src := authorInstallments[ai]
		for i := range src.LinkedTransactions {
			lt := &src.LinkedTransactions[i]
			if lt.UserID != edited.UserID || lt.AccountID != edited.AccountID {
				continue
			}
			data.linkedSourceIDByPartnerID[lt.ID] = src.ID
			if seen[lt.ID] {
				continue
			}
			seen[lt.ID] = true
			// Use the preloaded linked tx directly — it carries every column the
			// update loop needs (amount/date/description/category/installment).
			data.transactions = append(data.transactions, lt)
		}
	}

	slices.SortFunc(data.transactions, func(a, b *domain.Transaction) int {
		return lo.FromPtr(a.InstallmentNumber) - lo.FromPtr(b.InstallmentNumber)
	})
	return nil
}

func (s *transactionService) validateUpdateTransactionRequest(ctx context.Context, userID int, transaction domain.Transaction, req *domain.TransactionUpdateRequest) []*pkgErrors.ServiceError {
	errs := []*pkgErrors.ServiceError{}

	if transaction.OriginalUserID != nil && *transaction.OriginalUserID != userID && transaction.UserID != userID {
		errs = append(errs, pkgErrors.ErrParentTransactionBelongsToAnotherUser)
	}

	if req.TransactionType != nil && !req.TransactionType.IsValid() {
		errs = append(errs, pkgErrors.ErrInvalidTransactionType(*req.TransactionType))
	}

	// Transactions generated by a charge settlement are structurally bound to the
	// charge: their type cannot change and they cannot become recurring.
	if transaction.ChargeID != nil {
		if req.TransactionType != nil && *req.TransactionType != transaction.Type {
			errs = append(errs, pkgErrors.ErrChargeTransactionTypeCannotChange)
		}
		if req.RecurrenceSettings != nil {
			errs = append(errs, pkgErrors.ErrChargeTransactionRecurrenceNotAllowed)
		}
	}

	sourceIDs, _ := s.transactionRepo.GetSourceTransactionIDs(ctx, transaction.ID)
	isLinkedTransaction := len(sourceIDs) > 0
	if isLinkedTransaction {
		// amount, date, description, tags and category_id are allowed for linked tx edits.
		disallowedFieldSet := lo.FromPtr(req.AccountID) > 0 ||
			req.TransactionType != nil ||
			req.RecurrenceSettings != nil ||
			len(req.SplitSettings) > 0 ||
			req.DestinationAccountID != nil
		if disallowedFieldSet {
			errs = append(errs, pkgErrors.ErrLinkedTransactionDisallowedFieldChanged)
		}
	}

	if lo.FromPtr(req.AccountID) > 0 {
		if isLinkedTransaction {
			errs = append(errs, pkgErrors.ErrAccountCannotBeChangedForSharedTransactions)
		} else {
			_, err := s.services.Account.GetByID(ctx, userID, *req.AccountID)
			if err != nil {
				errs = append(errs, pkgErrors.NotFound("account"))
			}
		}
	}

	if lo.FromPtr(req.CategoryID) > 0 {
		_, err := s.services.Category.GetByID(ctx, userID, *req.CategoryID)
		if err != nil {
			errs = append(errs, pkgErrors.NotFound("category"))
		}
	}

	if req.Amount != nil && *req.Amount <= 0 {
		errs = append(errs, pkgErrors.ErrAmountMustBeGreaterThanZero)
	}

	if req.Date != nil && req.Date.IsZero() {
		errs = append(errs, pkgErrors.ErrDateIsRequired)
	}

	if req.Description != nil && strings.TrimSpace(*req.Description) == "" {
		errs = append(errs, pkgErrors.ErrDescriptionIsRequired)
	}

	if len(req.Tags) > 0 {
		for i, tag := range req.Tags {
			if strings.TrimSpace(tag.Name) == "" {
				errs = append(errs, pkgErrors.ErrTagNameCannotBeEmpty(i))
			}
		}
	}

	if req.RecurrenceSettings != nil {
		if rErrs := s.validateRecurrenceSettings(req.RecurrenceSettings); len(rErrs) > 0 {
			errs = append(errs, rErrs...)
		}
	}

	if lo.FromPtr(req.TransactionType) == domain.TransactionTypeTransfer {
		if req.DestinationAccountID == nil {
			errs = append(errs, pkgErrors.ErrMissingDestinationAccount)
		} else if req.AccountID != nil && *req.DestinationAccountID == *req.AccountID {
			errs = append(errs, pkgErrors.ErrTransferSourceMustDifferFromDestination)
		}

		if len(req.SplitSettings) > 0 {
			errs = append(errs, pkgErrors.ErrSplitSettingsNotAllowedForTransfer)
		}
	}

	if len(req.SplitSettings) > 0 {
		for i, splitSetting := range req.SplitSettings {
			if splitSetting.ConnectionID <= 0 {
				errs = append(errs, pkgErrors.ErrSplitSettingInvalidConnectionID(i))
			}

			if splitSetting.Percentage == nil && splitSetting.Amount == nil {
				errs = append(errs, pkgErrors.ErrSplitSettingPercentageOrAmountIsRequired(i))
			}

			if splitSetting.Percentage != nil && splitSetting.Amount != nil {
				errs = append(errs, pkgErrors.ErrSplitSettingPercentageAndAmountCannotBeUsedTogether(i))
			}

			if splitSetting.Percentage != nil && (*splitSetting.Percentage < 1 || *splitSetting.Percentage > 100) {
				errs = append(errs, pkgErrors.ErrSplitSettingPercentageMustBeBetween1And100(i))
			}

			if splitSetting.Amount != nil && *splitSetting.Amount <= 0 {
				errs = append(errs, pkgErrors.ErrSplitSettingAmountMustBeGreaterThanZero(i))
			}
		}
	}

	return errs
}

// maybeDispatchSplitUpdatedNotification fires split_updated notifications for
// partner-initiated edits that affect the linked split side. It is called after
// the DB transaction commits (NOTIF-04).
//
// Detection rules (D-01 through D-04):
//   - D-01: fires only on AddedSplit / RemovedSplit / linked-side amount change.
//   - D-02: cosmetic-only edits (category/description/date) do not notify. The
//     frontend always sends the current amount, so the linked-side arm compares
//     the requested amount against the previous one and only fires on a real
//     change (issue #205).
//   - D-03: self-edit guard — the original author editing their own tx never notifies.
//   - D-04: remove still notifies; entity_id points to the (soft-deleted) linked tx.
func (s *transactionService) maybeDispatchSplitUpdatedNotification(
	ctx context.Context,
	callerUserID int,
	sourceIDs []int,
	data *transactionUpdateData,
) {
	events := s.collectSplitUpdatedEvents(ctx, callerUserID, sourceIDs, data)
	if len(events) > 0 {
		//nolint:gosec,contextcheck // G118: intentional detached context — post-commit push dispatch must outlive request ctx (NOTIF-06)
		go s.services.Notification.Dispatch(context.Background(), events)
	}
}

// collectSplitUpdatedEvents builds (but does not dispatch) the split_updated
// notification events for a partner-initiated edit. It is split out from
// maybeDispatchSplitUpdatedNotification so the decision rules can be asserted
// directly in tests without racing the async dispatch goroutine.
func (s *transactionService) collectSplitUpdatedEvents(
	ctx context.Context,
	callerUserID int,
	sourceIDs []int,
	data *transactionUpdateData,
) []domain.NotificationEvent {
	changes := data.scenario
	var events []domain.NotificationEvent

	switch {
	case changes.AddedSplit():
		// D-03: only fire when partner-initiated (caller != original author).
		// Explicitly check for nil to avoid lo.FromPtr returning 0, which would
		// cause the guard to never fire for legacy rows with nil OriginalUserID.
		if data.previousTransaction.OriginalUserID != nil &&
			callerUserID == *data.previousTransaction.OriginalUserID {
			return nil
		}
		// The recipient must deep-link to the linked tx THEY own (just created on
		// their connection account), not the author's source tx — which the
		// recipient can't fetch (inbox /by-ids returns empty). Re-fetch the source
		// with its freshly-created linked transactions and map by UserID.
		linkedTxIDByRecipient := make(map[int]int)
		//nolint:contextcheck // intentional detached context — runs post-commit, must use a fresh connection (NOTIF-06)
		if srcTx, err := s.transactionRepo.SearchOne(context.Background(), domain.TransactionFilter{IDs: []int{data.previousTransaction.ID}}); err == nil && srcTx != nil {
			for _, lt := range srcTx.LinkedTransactions {
				if lt.UserID != callerUserID {
					linkedTxIDByRecipient[lt.UserID] = lt.ID
				}
			}
		}
		for _, ss := range data.req.SplitSettings {
			if ss.UserConnection == nil {
				continue
			}
			recipientID := ss.UserConnection.ToUserID
			if recipientID == callerUserID {
				recipientID = ss.UserConnection.FromUserID
			}
			if recipientID == callerUserID {
				continue
			}
			entityID, ok := linkedTxIDByRecipient[recipientID]
			if !ok {
				continue
			}
			events = append(events, domain.NotificationEvent{
				RecipientUserID: recipientID,
				ActorUserID:     callerUserID,
				Type:            domain.NotificationTypeSplitUpdated,
				EntityType:      "transaction",
				EntityID:        entityID,
				Amount:          lo.FromPtr(data.req.Amount),
				Description:     data.previousTransaction.Description,
				TxKind:          string(data.previousTransaction.Type),
			})
		}

	case changes.RemovedSplit():
		// D-03: only fire when partner-initiated; D-04: removal still notifies.
		// Explicitly check for nil to avoid lo.FromPtr returning 0, which would
		// cause the guard to never fire for legacy rows with nil OriginalUserID.
		if data.previousTransaction.OriginalUserID != nil &&
			callerUserID == *data.previousTransaction.OriginalUserID {
			return nil
		}
		for _, lt := range data.previousTransaction.LinkedTransactions {
			if lt.UserID == callerUserID {
				continue
			}
			events = append(events, domain.NotificationEvent{
				RecipientUserID: lt.UserID,
				ActorUserID:     callerUserID,
				Type:            domain.NotificationTypeSplitUpdated,
				EntityType:      "transaction",
				EntityID:        lt.ID, // deep-link to the (soft-deleted) linked tx
				Amount:          lt.Amount,
				Description:     data.previousTransaction.Description,
			})
		}

	case data.isLinkedTxEdit && data.req.Amount != nil && *data.req.Amount > 0 &&
		*data.req.Amount != data.previousTransaction.Amount:
		// Issue #205: notify the source owner ONLY when the partner actually
		// changes the amount. The partner can now also edit cosmetic fields
		// (date / description / category) on their side; those must not spam the
		// author with a split_updated notification. The frontend always sends the
		// current amount, so we compare against the read-only previousTransaction
		// snapshot (now a pristine value that the update loop never mutates) rather
		// than relying on amount presence alone.
		//
		// Caller IS the partner editing their linked tx amount.
		// Recipient = source transaction owner.
		for _, srcID := range sourceIDs {
			//nolint:contextcheck // intentional detached context for post-commit dispatch (NOTIF-06)
			sourceTx, err := s.transactionRepo.SearchOne(context.Background(), domain.TransactionFilter{
				IDs: []int{srcID},
			})
			if err != nil || sourceTx == nil {
				continue
			}
			if sourceTx.UserID == callerUserID {
				continue
			}
			events = append(events, domain.NotificationEvent{
				RecipientUserID: sourceTx.UserID,
				ActorUserID:     callerUserID,
				Type:            domain.NotificationTypeSplitUpdated,
				EntityType:      "transaction",
				EntityID:        srcID,
				Amount:          *data.req.Amount,
				Description:     sourceTx.Description,
			})
		}
	}

	return events
}
