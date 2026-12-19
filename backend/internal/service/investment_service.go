package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/finance_app/backend/internal/domain"
	"github.com/finance_app/backend/internal/repository"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/samber/lo"
)

// DefaultInvestmentCategoryName is the root category used for income/expense
// investment movements (valorização, desvalorização, dividendos) when the
// caller does not pick one. It is created on demand per user.
const DefaultInvestmentCategoryName = "Investimentos"

const defaultInvestmentCategoryEmoji = "📈"

type investmentService struct {
	dbTransaction  repository.DBTransaction
	accountRepo    repository.AccountRepository
	investmentRepo repository.InvestmentRepository
	services       *Services
}

func NewInvestmentService(repos *repository.Repositories, services *Services) InvestmentService {
	return &investmentService{
		dbTransaction:  repos.DBTransaction,
		accountRepo:    repos.Account,
		investmentRepo: repos.Investment,
		services:       services,
	}
}

// ---------------------------------------------------------------------------
// Accounts
// ---------------------------------------------------------------------------

// CreateAccount creates an investment account together with its assets. The
// account's initial balance is the sum of the assets' current balances, so the
// account balance matches the invested position from day one.
func (s *investmentService) CreateAccount(ctx context.Context, userID int, req *domain.CreateInvestmentAccountRequest) (*domain.Account, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, pkgErrors.ErrAccountNameRequired
	}
	if err := validateAssetInputs(req.Assets, true); err != nil {
		return nil, err
	}

	var initialBalance int64
	for _, a := range req.Assets {
		initialBalance += a.CurrentBalance
	}

	ctx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return nil, pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(ctx)

	account, err := s.accountRepo.Create(ctx, &domain.Account{
		UserID:                userID,
		Name:                  strings.TrimSpace(req.Name),
		Type:                  domain.AccountTypeInvestment,
		Description:           req.Description,
		AvatarBackgroundColor: req.AvatarBackgroundColor,
		InitialBalance:        initialBalance,
		IsActive:              true,
	})
	if err != nil {
		return nil, pkgErrors.Internal("failed to create account", err)
	}

	if err := s.createAssets(ctx, userID, account.ID, req.Assets); err != nil {
		return nil, err
	}

	if err := s.dbTransaction.Commit(ctx); err != nil {
		return nil, pkgErrors.Internal("failed to commit transaction", err)
	}

	return account, nil
}

// ConvertAccount turns an existing regular account into an investment account.
// By default the account balance is left untouched: the informed assets
// describe how the money already in the account is allocated.
//
// With req.AdjustBalance the difference between the sum of the assets and the
// current account balance is registered as appreciation (assets worth more
// than the balance) or depreciation (assets worth less), split across the
// assets in proportion to their balances. Each asset is stored with its
// position before the adjustment, so after it its position is exactly the
// informed balance and the account balance equals the sum of the assets.
func (s *investmentService) ConvertAccount(ctx context.Context, userID, accountID int, req *domain.ConvertToInvestmentAccountRequest) (*domain.Account, error) {
	account, err := s.services.Account.GetByID(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	if account.UserConnection != nil {
		return nil, pkgErrors.ErrInvestmentConnectionAccountNotAllowed
	}
	if account.Type == domain.AccountTypeInvestment {
		return nil, pkgErrors.ErrInvestmentAccountAlreadyInvestment
	}
	if err := validateAssetInputs(req.Assets, true); err != nil {
		return nil, err
	}

	adjustments := make([]int64, len(req.Assets))
	if req.AdjustBalance {
		balance, err := s.currentAccountBalance(ctx, userID, accountID)
		if err != nil {
			return nil, err
		}
		adjustments = splitAdjustment(sumAssetBalances(req.Assets)-balance, req.Assets)
	}

	// txCtx carries the DB transaction; the adjustment movements are created
	// after the commit with the original ctx, since TransactionService.Create
	// opens its own DB transaction and a committed *gorm.DB cannot be reused.
	txCtx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return nil, pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(txCtx)

	if err := s.investmentRepo.SetAccountType(txCtx, accountID, domain.AccountTypeInvestment); err != nil {
		return nil, pkgErrors.Internal("failed to update account type", err)
	}
	assets := make([]*domain.InvestmentAsset, 0, len(req.Assets))
	for i, input := range req.Assets {
		input.CurrentBalance -= adjustments[i]
		created, err := s.createAsset(txCtx, userID, accountID, input)
		if err != nil {
			return nil, err
		}
		assets = append(assets, created)
	}

	if err := s.dbTransaction.Commit(txCtx); err != nil {
		return nil, pkgErrors.Internal("failed to commit transaction", err)
	}

	if err := s.registerBalanceAdjustments(ctx, userID, assets, adjustments); err != nil {
		s.undoConversion(ctx, userID, accountID, assets)
		return nil, err
	}

	account.Type = domain.AccountTypeInvestment
	return account, nil
}

// ---------------------------------------------------------------------------
// Assets
// ---------------------------------------------------------------------------

func (s *investmentService) ListAssets(ctx context.Context, userID int, accountID *int) ([]*domain.InvestmentAsset, error) {
	options := domain.InvestmentAssetSearchOptions{UserIDs: []int{userID}}
	if accountID != nil {
		options.AccountIDs = []int{*accountID}
	}
	assets, err := s.investmentRepo.SearchAssets(ctx, options)
	if err != nil {
		return nil, pkgErrors.Internal("failed to list investment assets", err)
	}
	return assets, nil
}

// CreateAsset adds an asset to an existing investment account. When
// addToAccountBalance is true the asset's current balance is added to the
// account's initial balance (money that was not tracked yet); otherwise the
// asset is treated as an allocation of money already in the account.
func (s *investmentService) CreateAsset(ctx context.Context, userID, accountID int, input domain.InvestmentAssetInput, addToAccountBalance bool) (*domain.InvestmentAsset, error) {
	account, err := s.getInvestmentAccount(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	if err := validateAssetInputs([]domain.InvestmentAssetInput{input}, false); err != nil {
		return nil, err
	}

	// txCtx carries the DB transaction; the post-commit read below must use the
	// original ctx, since a committed *gorm.DB cannot be reused.
	txCtx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return nil, pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(txCtx)

	created, err := s.createAsset(txCtx, userID, accountID, input)
	if err != nil {
		return nil, err
	}

	if addToAccountBalance && input.CurrentBalance != 0 {
		account.InitialBalance += input.CurrentBalance
		if err := s.accountRepo.Update(txCtx, account); err != nil {
			return nil, pkgErrors.Internal("failed to update account balance", err)
		}
	}

	if err := s.dbTransaction.Commit(txCtx); err != nil {
		return nil, pkgErrors.Internal("failed to commit transaction", err)
	}

	return s.getAsset(ctx, userID, created.ID)
}

// UpdateAsset edits an asset's registration data (name, type, broker and the
// initially informed balance/quantity). The account balance is not changed.
func (s *investmentService) UpdateAsset(ctx context.Context, userID, assetID int, input domain.InvestmentAssetInput) (*domain.InvestmentAsset, error) {
	asset, err := s.getAsset(ctx, userID, assetID)
	if err != nil {
		return nil, err
	}
	if err := validateAssetInputs([]domain.InvestmentAssetInput{input}, false); err != nil {
		return nil, err
	}

	asset.Name = strings.TrimSpace(input.Name)
	asset.AssetType = input.AssetType
	asset.Broker = normalizeBroker(input.Broker)
	// Keep the return earned before the registration (initial balance minus
	// initial invested) when the initial balance is edited.
	asset.InitialInvested = input.CurrentBalance - (asset.InitialBalance - asset.InitialInvested)
	asset.InitialBalance = input.CurrentBalance
	asset.InitialQuantity = input.Quantity

	if err := s.investmentRepo.UpdateAsset(ctx, asset); err != nil {
		if errors.Is(err, repository.ErrInvestmentAssetDuplicateName) {
			return nil, pkgErrors.ErrInvestmentAssetDuplicateName
		}
		return nil, pkgErrors.Internal("failed to update investment asset", err)
	}

	return s.getAsset(ctx, userID, assetID)
}

// DeleteAsset removes an asset and its movement links. The transactions
// registered for it are kept as regular transactions on the account.
func (s *investmentService) DeleteAsset(ctx context.Context, userID, assetID int) error {
	if _, err := s.getAsset(ctx, userID, assetID); err != nil {
		return err
	}
	if err := s.investmentRepo.DeleteAsset(ctx, assetID); err != nil {
		return pkgErrors.Internal("failed to delete investment asset", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Movements
// ---------------------------------------------------------------------------

func (s *investmentService) ListMovements(ctx context.Context, userID, assetID int) ([]*domain.InvestmentMovement, error) {
	if _, err := s.getAsset(ctx, userID, assetID); err != nil {
		return nil, err
	}
	movements, err := s.investmentRepo.SearchMovements(ctx, domain.InvestmentMovementSearchOptions{AssetIDs: []int{assetID}})
	if err != nil {
		return nil, pkgErrors.Internal("failed to list investment movements", err)
	}
	return movements, nil
}

// CreateMovement registers an aporte, resgate, valorização, desvalorização or
// dividendo against an asset. It is backed by a regular transaction on the
// investment account (transfer for aporte/resgate, income/expense otherwise),
// so balances, listings and reports keep working unchanged.
func (s *investmentService) CreateMovement(ctx context.Context, userID, assetID int, req *domain.CreateInvestmentMovementRequest) (*domain.InvestmentMovement, error) {
	asset, err := s.getAsset(ctx, userID, assetID)
	if err != nil {
		return nil, err
	}
	return s.createMovement(ctx, userID, asset, req)
}

// createMovement registers a movement on an asset already loaded and scoped
// to the caller: it creates the backing transaction and links it.
func (s *investmentService) createMovement(ctx context.Context, userID int, asset *domain.InvestmentAsset, req *domain.CreateInvestmentMovementRequest) (*domain.InvestmentMovement, error) {
	if !req.Kind.IsValid() {
		return nil, pkgErrors.ErrInvestmentInvalidMovementKind
	}
	if req.Quantity != nil && (!req.Kind.AcceptsQuantity() || *req.Quantity <= 0) {
		return nil, pkgErrors.ErrInvestmentQuantityNotAllowed
	}

	txReq := &domain.TransactionCreateRequest{
		TransactionType: req.Kind.TransactionType(),
		Amount:          req.Amount,
		Date:            req.Date,
		Description:     strings.TrimSpace(req.Description),
	}
	if txReq.Description == "" {
		txReq.Description = defaultMovementDescription(req.Kind, asset.Name)
	}

	if req.Kind.IsTransfer() {
		if req.AccountID == nil || *req.AccountID <= 0 {
			return nil, pkgErrors.ErrInvestmentCounterpartAccountRequired
		}
		if *req.AccountID == asset.AccountID {
			return nil, pkgErrors.ErrInvestmentInvalidCounterpartAccount
		}
		counterpart, err := s.services.Account.GetByID(ctx, userID, *req.AccountID)
		if err != nil || counterpart == nil {
			return nil, pkgErrors.ErrInvestmentInvalidCounterpartAccount
		}
		if req.Kind == domain.InvestmentMovementKindContribution {
			txReq.AccountID = *req.AccountID
			txReq.DestinationAccountID = lo.ToPtr(asset.AccountID)
		} else {
			txReq.AccountID = asset.AccountID
			txReq.DestinationAccountID = lo.ToPtr(*req.AccountID)
		}
	} else {
		txReq.AccountID = asset.AccountID
		categoryID, err := s.resolveCategory(ctx, userID, req.CategoryID)
		if err != nil {
			return nil, err
		}
		txReq.CategoryID = categoryID
	}

	// TransactionService.Create owns its own DB transaction (DBTransaction is
	// not re-entrant), so the movement link is written afterwards and the
	// transaction is compensated if that write fails.
	txID, err := s.services.Transaction.Create(ctx, userID, txReq)
	if err != nil {
		return nil, err
	}

	created, err := s.investmentRepo.CreateMovement(ctx, &domain.InvestmentMovement{
		AssetID:       asset.ID,
		TransactionID: txID,
		Kind:          req.Kind,
		Quantity:      req.Quantity,
	})
	if err != nil {
		_ = s.services.Transaction.Delete(ctx, userID, txID, domain.TransactionPropagationSettingsAll)
		return nil, pkgErrors.Internal("failed to register investment movement", err)
	}

	movements, err := s.investmentRepo.SearchMovements(ctx, domain.InvestmentMovementSearchOptions{IDs: []int{created.ID}})
	if err != nil {
		return nil, pkgErrors.Internal("failed to load investment movement", err)
	}
	if len(movements) == 0 {
		return created, nil
	}
	return movements[0], nil
}

// DeleteMovement deletes the movement and its backing transaction (including
// the linked leg of a transfer).
func (s *investmentService) DeleteMovement(ctx context.Context, userID, movementID int) error {
	movements, err := s.investmentRepo.SearchMovements(ctx, domain.InvestmentMovementSearchOptions{IDs: []int{movementID}})
	if err != nil {
		return pkgErrors.Internal("failed to load investment movement", err)
	}
	if len(movements) == 0 {
		return pkgErrors.NotFound("investment movement")
	}
	movement := movements[0]
	if _, err := s.getAsset(ctx, userID, movement.AssetID); err != nil {
		return err
	}

	if err := s.services.Transaction.Delete(ctx, userID, movement.TransactionID, domain.TransactionPropagationSettingsAll); err != nil {
		return err
	}
	if err := s.investmentRepo.DeleteMovement(ctx, movementID); err != nil {
		return pkgErrors.Internal("failed to delete investment movement", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (s *investmentService) getInvestmentAccount(ctx context.Context, userID, accountID int) (*domain.Account, error) {
	account, err := s.services.Account.GetByID(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	if account.Type != domain.AccountTypeInvestment {
		return nil, pkgErrors.ErrInvestmentAccountNotInvestment
	}
	return account, nil
}

// getAsset loads an asset scoped to the caller. A row owned by another user
// reads as NotFound so existence never leaks across users.
func (s *investmentService) getAsset(ctx context.Context, userID, assetID int) (*domain.InvestmentAsset, error) {
	assets, err := s.investmentRepo.SearchAssets(ctx, domain.InvestmentAssetSearchOptions{
		IDs:     []int{assetID},
		UserIDs: []int{userID},
	})
	if err != nil {
		return nil, pkgErrors.Internal("failed to load investment asset", err)
	}
	if len(assets) == 0 {
		return nil, pkgErrors.NotFound("investment asset")
	}
	return assets[0], nil
}

func (s *investmentService) createAssets(ctx context.Context, userID, accountID int, inputs []domain.InvestmentAssetInput) error {
	for _, input := range inputs {
		if _, err := s.createAsset(ctx, userID, accountID, input); err != nil {
			return err
		}
	}
	return nil
}

func (s *investmentService) createAsset(ctx context.Context, userID, accountID int, input domain.InvestmentAssetInput) (*domain.InvestmentAsset, error) {
	created, err := s.investmentRepo.CreateAsset(ctx, &domain.InvestmentAsset{
		UserID:          userID,
		AccountID:       accountID,
		Name:            strings.TrimSpace(input.Name),
		AssetType:       input.AssetType,
		Broker:          normalizeBroker(input.Broker),
		InitialBalance:  input.CurrentBalance,
		InitialInvested: input.CurrentBalance,
		InitialQuantity: input.Quantity,
	})
	if err != nil {
		if errors.Is(err, repository.ErrInvestmentAssetDuplicateName) {
			return nil, pkgErrors.ErrInvestmentAssetDuplicateName
		}
		return nil, pkgErrors.Internal("failed to create investment asset", err)
	}
	return created, nil
}

// currentAccountBalance returns the account balance as shown in the app: the
// accumulated balance up to the current month, settlements excluded.
func (s *investmentService) currentAccountBalance(ctx context.Context, userID, accountID int) (int64, error) {
	now := time.Now().UTC()
	result, err := s.services.Transaction.GetBalance(ctx, userID, domain.Period{Month: int(now.Month()), Year: now.Year()}, domain.BalanceFilter{
		AccountIDs:      []int{accountID},
		Accumulated:     true,
		HideSettlements: true,
	})
	if err != nil {
		return 0, err
	}
	return result.Balance, nil
}

// registerBalanceAdjustments creates, dated today, one appreciation (positive
// adjustment) or depreciation (negative adjustment) per asset. On failure the
// movements already created are deleted.
func (s *investmentService) registerBalanceAdjustments(ctx context.Context, userID int, assets []*domain.InvestmentAsset, adjustments []int64) error {
	now := time.Now().UTC()
	date := domain.Date{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)}

	created := make([]*domain.InvestmentMovement, 0, len(assets))
	for i, asset := range assets {
		adjustment := adjustments[i]
		if adjustment == 0 {
			continue
		}
		kind := domain.InvestmentMovementKindAppreciation
		if adjustment < 0 {
			kind = domain.InvestmentMovementKindDepreciation
			adjustment = -adjustment
		}
		movement, err := s.createMovement(ctx, userID, asset, &domain.CreateInvestmentMovementRequest{
			Kind:        kind,
			Amount:      adjustment,
			Date:        date,
			Description: "Ajuste de saldo - " + asset.Name,
		})
		if err != nil {
			for _, m := range created {
				_ = s.DeleteMovement(ctx, userID, m.ID)
			}
			return err
		}
		created = append(created, movement)
	}
	return nil
}

// undoConversion is the best-effort compensation when a conversion fails
// after its DB transaction was committed: it removes the created assets and
// restores the account to a regular one.
func (s *investmentService) undoConversion(ctx context.Context, userID, accountID int, assets []*domain.InvestmentAsset) {
	for _, asset := range assets {
		_ = s.investmentRepo.DeleteAsset(ctx, asset.ID)
	}
	_ = s.investmentRepo.SetAccountType(ctx, accountID, domain.AccountTypeChecking)
}

// resolveCategory validates the requested category or falls back to the
// user's root "Investimentos" category, creating it when missing.
func (s *investmentService) resolveCategory(ctx context.Context, userID int, categoryID *int) (int, error) {
	if categoryID != nil && *categoryID > 0 {
		if _, err := s.services.Category.GetByID(ctx, userID, *categoryID); err != nil {
			return 0, err
		}
		return *categoryID, nil
	}

	existing, err := s.services.Category.Search(ctx, domain.CategorySearchOptions{
		UserIDs:       []int{userID},
		Name:          lo.ToPtr(DefaultInvestmentCategoryName),
		OnlyRootLevel: true,
		Limit:         1,
	})
	if err != nil {
		return 0, pkgErrors.Internal("failed to search investment category", err)
	}
	if len(existing) > 0 {
		return existing[0].ID, nil
	}

	created, err := s.services.Category.Create(ctx, userID, &domain.Category{
		Name:  DefaultInvestmentCategoryName,
		Emoji: lo.ToPtr(defaultInvestmentCategoryEmoji),
	})
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

func validateAssetInputs(inputs []domain.InvestmentAssetInput, requireAtLeastOne bool) error {
	if requireAtLeastOne && len(inputs) == 0 {
		return pkgErrors.ErrInvestmentAssetsRequired
	}

	var errs pkgErrors.ServiceErrors
	for i, input := range inputs {
		if strings.TrimSpace(input.Name) == "" {
			errs = append(errs, pkgErrors.ErrInvestmentAssetNameRequired(i))
		}
		if !input.AssetType.IsValid() {
			errs = append(errs, pkgErrors.ErrInvestmentInvalidAssetType(i))
		}
		if input.CurrentBalance < 0 {
			errs = append(errs, pkgErrors.ErrInvestmentNegativeBalance(i))
		}
		if input.Quantity < 0 {
			errs = append(errs, pkgErrors.ErrInvestmentInvalidQuantity(i))
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func normalizeBroker(broker *string) *string {
	if broker == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*broker)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func defaultMovementDescription(kind domain.InvestmentMovementKind, assetName string) string {
	labels := map[domain.InvestmentMovementKind]string{
		domain.InvestmentMovementKindContribution: "Aporte",
		domain.InvestmentMovementKindWithdrawal:   "Resgate",
		domain.InvestmentMovementKindAppreciation: "Valorização",
		domain.InvestmentMovementKindDepreciation: "Desvalorização",
		domain.InvestmentMovementKindDividend:     "Dividendos",
	}
	return fmt.Sprintf("%s - %s", labels[kind], assetName)
}

func sumAssetBalances(inputs []domain.InvestmentAssetInput) int64 {
	var total int64
	for _, in := range inputs {
		total += in.CurrentBalance
	}
	return total
}

// splitAdjustment distributes diff across the assets in proportion to their
// balances. Every share has the sign of diff; the rounding remainder goes to
// the largest asset (to the first one when all balances are zero), so the
// shares always add up to diff. big.Int avoids overflowing diff × balance.
func splitAdjustment(diff int64, inputs []domain.InvestmentAssetInput) []int64 {
	shares := make([]int64, len(inputs))
	if diff == 0 || len(inputs) == 0 {
		return shares
	}

	total := sumAssetBalances(inputs)
	largest := 0
	for i, in := range inputs {
		if in.CurrentBalance > inputs[largest].CurrentBalance {
			largest = i
		}
	}
	if total == 0 {
		shares[largest] = diff
		return shares
	}

	var allocated int64
	bigDiff, bigTotal := big.NewInt(diff), big.NewInt(total)
	for i, in := range inputs {
		share := new(big.Int).Mul(bigDiff, big.NewInt(in.CurrentBalance))
		shares[i] = share.Quo(share, bigTotal).Int64()
		allocated += shares[i]
	}
	shares[largest] += diff - allocated
	return shares
}
