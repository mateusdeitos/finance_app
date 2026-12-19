package service

import (
	"context"
	"fmt"

	"github.com/finance_app/backend/internal/domain"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/samber/lo"
)

func daysFromToday(days int) domain.Date {
	d := today()
	return domain.Date{Time: d.AddDate(0, 0, days)}
}

func (s *InvestmentServiceWithDBSuite) createTransfer(ctx context.Context, userID, fromID, toID int, amount int64, date domain.Date) {
	_, err := s.Services.Transaction.Create(ctx, userID, &domain.TransactionCreateRequest{
		TransactionType:      domain.TransactionTypeTransfer,
		AccountID:            fromID,
		DestinationAccountID: lo.ToPtr(toID),
		Amount:               amount,
		Date:                 date,
		Description:          "transferência antiga",
	})
	s.Require().NoError(err)
}

// convertWithAsset converts account into an investment account holding one
// asset with the given balance and returns that asset.
func (s *InvestmentServiceWithDBSuite) convertWithAsset(ctx context.Context, userID, accountID int, balance int64) *domain.InvestmentAsset {
	_, err := s.Services.Investment.ConvertAccount(ctx, userID, accountID, &domain.ConvertToInvestmentAccountRequest{
		Assets: []domain.InvestmentAssetInput{cdbInput("CDB", balance)},
	})
	s.Require().NoError(err)
	assets, err := s.Services.Investment.ListAssets(ctx, userID, lo.ToPtr(accountID))
	s.Require().NoError(err)
	s.Require().Len(assets, 1)
	return assets[0]
}

func (s *InvestmentServiceWithDBSuite) TestLinkTransfers_BeforeRegistration_RemainingIsGain() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	checking, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	brokerage, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)

	// R$ 1.000 deposited 10 days ago, worth R$ 1.200 at conversion.
	s.createTransfer(ctx, user.ID, checking.ID, brokerage.ID, 100_000, daysFromToday(-10))
	asset := s.convertWithAsset(ctx, user.ID, brokerage.ID, 120_000)
	s.Equal(int64(120_000), asset.InitialInvested)

	transfers, err := s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Equal(domain.InvestmentMovementKindContribution, transfers[0].Kind)
	s.Equal(int64(100_000), transfers[0].Amount)
	s.True(transfers[0].BeforeRegistration)
	s.Require().NotNil(transfers[0].CounterpartAccountID)
	s.Equal(checking.ID, *transfers[0].CounterpartAccountID)

	linked, err := s.Services.InvestmentLink.LinkTransfers(ctx, user.ID, asset.ID, &domain.LinkInvestmentTransfersRequest{
		TransactionIDs:  []int{transfers[0].TransactionID},
		RemainingIsGain: true,
	})
	s.Require().NoError(err)
	s.Equal(int64(20_000), linked.InitialBalance)
	s.Equal(int64(0), linked.InitialInvested)
	s.Equal(int64(120_000), linked.Summary.CurrentBalance, "position unchanged")
	s.Equal(int64(100_000), linked.Summary.Contributions)
	s.Equal(int64(100_000), linked.Summary.Invested, "principal is the linked deposit")
	s.Equal(int64(100_000), s.accumulatedBalance(ctx, user.ID, brokerage.ID), "no transaction created")

	movements, err := s.Services.Investment.ListMovements(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Require().Len(movements, 1)
	s.Equal(domain.InvestmentMovementKindContribution, movements[0].Kind)
	s.Require().NotNil(movements[0].CounterpartAccountID)
	s.Equal(checking.ID, *movements[0].CounterpartAccountID)

	transfers, err = s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Empty(transfers, "a linked transfer is no longer linkable")

	// Editing the initial balance keeps the pre-registration return.
	updated, err := s.Services.Investment.UpdateAsset(ctx, user.ID, asset.ID, domain.InvestmentAssetInput{
		Name: "CDB", AssetType: domain.InvestmentAssetTypeCDB, CurrentBalance: 25_000, Quantity: 1,
	})
	s.Require().NoError(err)
	s.Equal(int64(5_000), updated.InitialInvested)

	// Unlinking puts the amount back into the initial balance and principal
	// and keeps the transfer.
	s.Require().NoError(s.Services.InvestmentLink.UnlinkMovement(ctx, user.ID, movements[0].ID))
	unlinked := s.assetByID(ctx, user.ID, asset.ID)
	s.Equal(int64(125_000), unlinked.InitialBalance)
	s.Equal(int64(105_000), unlinked.InitialInvested)
	s.Equal(int64(125_000), unlinked.Summary.CurrentBalance)
	s.Equal(int64(100_000), s.accumulatedBalance(ctx, user.ID, brokerage.ID))
	transfers, err = s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Len(transfers, 1, "the transfer is linkable again")
}

func (s *InvestmentServiceWithDBSuite) TestLinkTransfers_AfterRegistrationAndWithdrawal_RemainingAsPrincipal() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	checking, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	brokerage, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)

	// R$ 100 withdrawn 5 days before the conversion (already reflected in the
	// informed R$ 500) and R$ 300 deposited after it.
	s.createTransfer(ctx, user.ID, brokerage.ID, checking.ID, 10_000, daysFromToday(-5))
	asset := s.convertWithAsset(ctx, user.ID, brokerage.ID, 50_000)
	s.createTransfer(ctx, user.ID, checking.ID, brokerage.ID, 30_000, daysFromToday(1))

	transfers, err := s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2)
	byKind := lo.KeyBy(transfers, func(t *domain.LinkableTransfer) domain.InvestmentMovementKind { return t.Kind })
	s.Require().Contains(byKind, domain.InvestmentMovementKindWithdrawal)
	s.Require().Contains(byKind, domain.InvestmentMovementKindContribution)
	s.True(byKind[domain.InvestmentMovementKindWithdrawal].BeforeRegistration)
	s.False(byKind[domain.InvestmentMovementKindContribution].BeforeRegistration)

	linked, err := s.Services.InvestmentLink.LinkTransfers(ctx, user.ID, asset.ID, &domain.LinkInvestmentTransfersRequest{
		TransactionIDs:  []int{transfers[0].TransactionID, transfers[1].TransactionID},
		RemainingIsGain: false,
	})
	s.Require().NoError(err)
	s.Equal(int64(60_000), linked.InitialBalance)
	s.Equal(int64(60_000), linked.InitialInvested)
	s.Equal(int64(30_000), linked.Summary.Contributions)
	s.Equal(int64(10_000), linked.Summary.Withdrawals)
	s.Equal(int64(80_000), linked.Summary.CurrentBalance, "informed R$ 500 + later R$ 300")
	s.Equal(int64(80_000), linked.Summary.Invested)
}

func (s *InvestmentServiceWithDBSuite) TestLinkTransfers_Validation() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	checking, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	brokerage, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	category, err := s.createTestCategory(ctx, user)
	s.Require().NoError(err)

	s.createTransfer(ctx, user.ID, checking.ID, brokerage.ID, 1_000, daysFromToday(-1))
	incomeID, err := s.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeIncome,
		AccountID:       brokerage.ID,
		CategoryID:      category.ID,
		Amount:          500,
		Date:            today(),
		Description:     "não é transferência",
	})
	s.Require().NoError(err)
	asset := s.convertWithAsset(ctx, user.ID, brokerage.ID, 1_500)
	transfers, err := s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1, "only transfers are linkable")
	transferID := transfers[0].TransactionID

	// Another user's transfer.
	other, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	otherA, err := s.createTestAccount(ctx, other)
	s.Require().NoError(err)
	otherB, err := s.createTestAccount(ctx, other)
	s.Require().NoError(err)
	s.createTransfer(ctx, other.ID, otherA.ID, otherB.ID, 700, today())
	otherAsset := s.convertWithAsset(ctx, other.ID, otherB.ID, 700)
	otherTransfers, err := s.Services.InvestmentLink.ListLinkableTransfers(ctx, other.ID, otherAsset.ID)
	s.Require().NoError(err)
	s.Require().Len(otherTransfers, 1)

	link := func(ids ...int) error {
		_, err := s.Services.InvestmentLink.LinkTransfers(ctx, user.ID, asset.ID, &domain.LinkInvestmentTransfersRequest{TransactionIDs: ids})
		return err
	}
	s.ErrorIs(link(), pkgErrors.ErrInvestmentTransfersRequired)
	s.assertNotLinkable(link(incomeID), 0, "not a transfer")
	s.assertNotLinkable(link(otherTransfers[0].TransactionID), 0, "another user's transfer")
	s.assertNotLinkable(link(transferID, transferID), 1, "duplicated in the request")
	s.Require().NoError(link(transferID))
	s.assertNotLinkable(link(transferID), 0, "already linked")

	_, err = s.Services.InvestmentLink.ListLinkableTransfers(ctx, user.ID, otherAsset.ID)
	s.True(pkgErrors.IsNotFound(err), "another user's asset reads as not found")

	appreciation, err := s.Services.Investment.CreateMovement(ctx, user.ID, asset.ID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindAppreciation, Amount: 100, Date: today(),
	})
	s.Require().NoError(err)
	s.ErrorIs(s.Services.InvestmentLink.UnlinkMovement(ctx, user.ID, appreciation.ID), pkgErrors.ErrInvestmentMovementNotTransfer)
	s.True(pkgErrors.IsNotFound(s.Services.InvestmentLink.UnlinkMovement(ctx, other.ID, appreciation.ID)))
}


func (s *InvestmentServiceWithDBSuite) assertNotLinkable(err error, index int, msg string) {
	s.T().Helper()
	svcErr, ok := pkgErrors.AsServiceError(err)
	s.Require().True(ok, "%s: expected a *ServiceError, got %v", msg, err)
	s.Contains(svcErr.Tags, string(pkgErrors.ErrorTagInvestmentTransferNotLinkable), msg)
	s.Contains(svcErr.Tags, fmt.Sprintf("index_%d", index), msg)
}
