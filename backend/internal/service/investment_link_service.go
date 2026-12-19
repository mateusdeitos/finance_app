package service

import (
	"context"
	"errors"
	"time"

	"github.com/finance_app/backend/internal/domain"
	"github.com/finance_app/backend/internal/repository"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"gorm.io/gorm"
)

// NewInvestmentLinkService exposes the transfer-linking operations of the
// investment service. It is a separate interface only to keep each interface
// small; both share the same implementation and ownership checks.
func NewInvestmentLinkService(repos *repository.Repositories, services *Services) InvestmentLinkService {
	return &investmentService{
		dbTransaction:  repos.DBTransaction,
		accountRepo:    repos.Account,
		investmentRepo: repos.Investment,
		services:       services,
	}
}

// ListLinkableTransfers lists the transfers into or out of the asset's account
// that are not linked to any asset yet.
func (s *investmentService) ListLinkableTransfers(ctx context.Context, userID, assetID int) ([]*domain.LinkableTransfer, error) {
	asset, err := s.getAsset(ctx, userID, assetID)
	if err != nil {
		return nil, err
	}
	transfers, err := s.investmentRepo.SearchLinkableTransfers(ctx, userID, asset.AccountID)
	if err != nil {
		return nil, pkgErrors.Internal("failed to list linkable transfers", err)
	}
	for _, t := range transfers {
		t.BeforeRegistration = isBeforeRegistration(t.Date, asset)
	}
	return transfers, nil
}

// LinkTransfers links existing transfers to the asset as contributions
// (transfers into the account) or withdrawals (transfers out of it). No
// transaction is created or changed, so the account balance stays the same.
//
// A transfer made after the asset was registered simply adds to (or subtracts
// from) the position, like a movement created in the app. A transfer made on
// or before the registration day is already part of the balance informed at
// registration, so its amount is moved out of the initial balance: the
// position is unchanged and the invested principal now comes from the
// transfer. req.RemainingIsGain then decides whether what is left of the
// initial balance is return earned before the registration (invested
// principal = linked transfers only) or still invested principal.
func (s *investmentService) LinkTransfers(ctx context.Context, userID, assetID int, req *domain.LinkInvestmentTransfersRequest) (*domain.InvestmentAsset, error) {
	asset, err := s.getAsset(ctx, userID, assetID)
	if err != nil {
		return nil, err
	}
	if len(req.TransactionIDs) == 0 {
		return nil, pkgErrors.ErrInvestmentTransfersRequired
	}

	candidates, err := s.investmentRepo.SearchLinkableTransfers(ctx, userID, asset.AccountID)
	if err != nil {
		return nil, pkgErrors.Internal("failed to list linkable transfers", err)
	}
	byID := make(map[int]*domain.LinkableTransfer, len(candidates))
	for _, c := range candidates {
		byID[c.TransactionID] = c
	}

	selected := make([]*domain.LinkableTransfer, len(req.TransactionIDs))
	seen := make(map[int]bool, len(req.TransactionIDs))
	for i, id := range req.TransactionIDs {
		transfer, ok := byID[id]
		if !ok || seen[id] {
			return nil, pkgErrors.ErrInvestmentTransferNotLinkable(i)
		}
		seen[id] = true
		selected[i] = transfer
	}

	txCtx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return nil, pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(txCtx)

	var initialDelta int64
	linkedBeforeRegistration := false
	for i, transfer := range selected {
		_, err := s.investmentRepo.CreateMovement(txCtx, &domain.InvestmentMovement{
			AssetID:       asset.ID,
			TransactionID: transfer.TransactionID,
			Kind:          transfer.Kind,
		})
		if err != nil {
			// The unique index on transaction_id rejects a transfer linked
			// concurrently by another request.
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return nil, pkgErrors.ErrInvestmentTransferNotLinkable(i)
			}
			return nil, pkgErrors.Internal("failed to link transfer", err)
		}
		if isBeforeRegistration(transfer.Date, asset) {
			linkedBeforeRegistration = true
			initialDelta -= signedTransferAmount(transfer.Kind, transfer.Amount)
		}
	}

	if linkedBeforeRegistration {
		asset.InitialBalance += initialDelta
		asset.InitialInvested += initialDelta
		if req.RemainingIsGain {
			asset.InitialInvested = 0
		}
		err = s.investmentRepo.UpdateAsset(txCtx, asset)
		if err != nil {
			return nil, pkgErrors.Internal("failed to update investment asset", err)
		}
	}

	err = s.dbTransaction.Commit(txCtx)
	if err != nil {
		return nil, pkgErrors.Internal("failed to commit transaction", err)
	}
	return s.getAsset(ctx, userID, assetID)
}

// UnlinkMovement removes a contribution/withdrawal from its asset and keeps
// the transfer as a plain transfer. For a transfer made on or before the
// asset's registration the amount goes back into the initial balance (and
// invested principal), so the position is unchanged; for a later one the
// position simply drops it.
func (s *investmentService) UnlinkMovement(ctx context.Context, userID, movementID int) error {
	movements, err := s.investmentRepo.SearchMovements(ctx, domain.InvestmentMovementSearchOptions{IDs: []int{movementID}})
	if err != nil {
		return pkgErrors.Internal("failed to load investment movement", err)
	}
	if len(movements) == 0 {
		return pkgErrors.NotFound("investment movement")
	}
	movement := movements[0]
	asset, err := s.getAsset(ctx, userID, movement.AssetID)
	if err != nil {
		return err
	}
	if !movement.Kind.IsTransfer() {
		return pkgErrors.ErrInvestmentMovementNotTransfer
	}

	txCtx, err := s.dbTransaction.Begin(ctx)
	if err != nil {
		return pkgErrors.Internal("failed to begin transaction", err)
	}
	defer s.dbTransaction.Rollback(txCtx)

	err = s.investmentRepo.DeleteMovement(txCtx, movement.ID)
	if err != nil {
		return pkgErrors.Internal("failed to unlink investment movement", err)
	}
	if isBeforeRegistration(movement.Date, asset) {
		delta := signedTransferAmount(movement.Kind, movement.Amount)
		asset.InitialBalance += delta
		asset.InitialInvested += delta
		err = s.investmentRepo.UpdateAsset(txCtx, asset)
		if err != nil {
			return pkgErrors.Internal("failed to update investment asset", err)
		}
	}

	err = s.dbTransaction.Commit(txCtx)
	if err != nil {
		return pkgErrors.Internal("failed to commit transaction", err)
	}
	return nil
}

// isBeforeRegistration reports whether a transfer dated date was already part
// of the balance informed when the asset was registered (same day included).
func isBeforeRegistration(date time.Time, asset *domain.InvestmentAsset) bool {
	if asset.CreatedAt == nil {
		return false
	}
	created := asset.CreatedAt.UTC()
	registrationDay := time.Date(created.Year(), created.Month(), created.Day(), 0, 0, 0, 0, time.UTC)
	transferDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return !transferDay.After(registrationDay)
}

// signedTransferAmount is the effect of a transfer movement on the position:
// +amount for a contribution, -amount for a withdrawal.
func signedTransferAmount(kind domain.InvestmentMovementKind, amount int64) int64 {
	if kind == domain.InvestmentMovementKindWithdrawal {
		return -amount
	}
	return amount
}
