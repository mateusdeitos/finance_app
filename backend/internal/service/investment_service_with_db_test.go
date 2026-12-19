package service

import (
	"context"
	"testing"
	"time"

	"github.com/finance_app/backend/internal/domain"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
)

// InvestmentServiceWithDBSuite covers investment accounts end to end against
// real PostgreSQL: account creation/conversion, asset summaries derived from
// movements, the transactions backing each movement and ownership scoping.
type InvestmentServiceWithDBSuite struct {
	ServiceTestWithDBSuite
}

func TestInvestmentServiceWithDB(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping DB integration test in short mode")
	}
	suite.Run(t, new(InvestmentServiceWithDBSuite))
}

func cdbInput(name string, balance int64) domain.InvestmentAssetInput {
	return domain.InvestmentAssetInput{
		Name:           name,
		AssetType:      domain.InvestmentAssetTypeCDB,
		Broker:         lo.ToPtr("XP Investimentos"),
		CurrentBalance: balance,
		Quantity:       1,
	}
}

func (s *InvestmentServiceWithDBSuite) accumulatedBalance(ctx context.Context, userID, accountID int) int64 {
	now := time.Now()
	res, err := s.Services.Transaction.GetBalance(ctx, userID, domain.Period{Month: int(now.Month()), Year: now.Year()}, domain.BalanceFilter{
		AccountIDs:      []int{accountID},
		Accumulated:     true,
		HideSettlements: true,
	})
	s.Require().NoError(err)
	return res.Balance
}

func (s *InvestmentServiceWithDBSuite) assetByID(ctx context.Context, userID, assetID int) *domain.InvestmentAsset {
	assets, err := s.Services.Investment.ListAssets(ctx, userID, nil)
	s.Require().NoError(err)
	for _, a := range assets {
		if a.ID == assetID {
			return a
		}
	}
	s.FailNow("asset not found", "asset %d", assetID)
	return nil
}

func today() domain.Date {
	now := time.Now().UTC()
	return domain.Date{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)}
}

func (s *InvestmentServiceWithDBSuite) TestCreateAccount_SetsTypeInitialBalanceAndAssets() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)

	account, err := s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name: "Corretora",
		Assets: []domain.InvestmentAssetInput{
			cdbInput("CDB Banco X", 100_000),
			{Name: "PETR4", AssetType: domain.InvestmentAssetTypeStock, CurrentBalance: 50_000, Quantity: 10},
		},
	})
	s.Require().NoError(err)
	s.Equal(domain.AccountTypeInvestment, account.Type)
	s.Equal(int64(150_000), account.InitialBalance)

	reloaded, err := s.Services.Account.GetByID(ctx, user.ID, account.ID)
	s.Require().NoError(err)
	s.Equal(domain.AccountTypeInvestment, reloaded.Type)

	assets, err := s.Services.Investment.ListAssets(ctx, user.ID, &account.ID)
	s.Require().NoError(err)
	s.Require().Len(assets, 2)
	s.Equal("CDB Banco X", assets[0].Name)
	s.Equal("XP Investimentos", lo.FromPtr(assets[0].Broker))
	s.Equal(int64(100_000), assets[0].Summary.CurrentBalance)
	s.Equal("PETR4", assets[1].Name)
	s.InDelta(10, assets[1].Summary.Quantity, 1e-9)

	s.Equal(int64(150_000), s.accumulatedBalance(ctx, user.ID, account.ID))
}

func (s *InvestmentServiceWithDBSuite) TestCreateAccount_Validation() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)

	_, err = s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{Name: "X"})
	s.ErrorIs(err, pkgErrors.ErrInvestmentAssetsRequired)

	_, err = s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name:   "X",
		Assets: []domain.InvestmentAssetInput{{Name: "", AssetType: "nope", CurrentBalance: -1}},
	})
	s.Require().Error(err)
	var httpErr *pkgErrors.TaggedHTTPError
	s.Require().ErrorAs(pkgErrors.ToHTTPError(err), &httpErr)
	s.Contains(httpErr.Tags, string(pkgErrors.ErrorTagInvestmentAssetNameRequired))
	s.Contains(httpErr.Tags, string(pkgErrors.ErrorTagInvestmentInvalidAssetType))
	s.Contains(httpErr.Tags, string(pkgErrors.ErrorTagInvestmentNegativeBalance))

	_, err = s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name:   "X",
		Assets: []domain.InvestmentAssetInput{cdbInput("Dup", 1), cdbInput("dup", 1)},
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentAssetDuplicateName)

	// Nothing was persisted by the failed (rolled back) attempts.
	assets, err := s.Services.Investment.ListAssets(ctx, user.ID, nil)
	s.Require().NoError(err)
	s.Empty(assets)
}

func (s *InvestmentServiceWithDBSuite) TestConvertAccount_PreservesBalance() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	account, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	category, err := s.createTestCategory(ctx, user)
	s.Require().NoError(err)

	_, err = s.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeIncome,
		AccountID:       account.ID,
		CategoryID:      category.ID,
		Amount:          80_000,
		Date:            today(),
		Description:     "saldo antigo",
	})
	s.Require().NoError(err)
	s.Require().Equal(int64(80_000), s.accumulatedBalance(ctx, user.ID, account.ID))

	converted, err := s.Services.Investment.ConvertAccount(ctx, user.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 80_000)},
	})
	s.Require().NoError(err)
	s.Equal(domain.AccountTypeInvestment, converted.Type)
	s.Equal(int64(80_000), s.accumulatedBalance(ctx, user.ID, account.ID))

	_, err = s.Services.Investment.ConvertAccount(ctx, user.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets: []domain.InvestmentAssetInput{cdbInput("Other", 1)},
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentAccountAlreadyInvestment)
}

// accountWithIncome creates a regular account whose balance is amount.
func (s *InvestmentServiceWithDBSuite) accountWithIncome(ctx context.Context, amount int64) (*domain.User, *domain.Account) {
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	account, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	category, err := s.createTestCategory(ctx, user)
	s.Require().NoError(err)
	_, err = s.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeIncome,
		AccountID:       account.ID,
		CategoryID:      category.ID,
		Amount:          amount,
		Date:            today(),
		Description:     "saldo antigo",
	})
	s.Require().NoError(err)
	s.Require().Equal(amount, s.accumulatedBalance(ctx, user.ID, account.ID))
	return user, account
}

func (s *InvestmentServiceWithDBSuite) convertedAssets(ctx context.Context, userID, accountID int) map[string]*domain.InvestmentAsset {
	assets, err := s.Services.Investment.ListAssets(ctx, userID, lo.ToPtr(accountID))
	s.Require().NoError(err)
	return lo.KeyBy(assets, func(a *domain.InvestmentAsset) string { return a.Name })
}

func (s *InvestmentServiceWithDBSuite) TestConvertAccount_AdjustBalance_AppreciationWhenAssetsAboveBalance() {
	ctx := context.Background()
	user, account := s.accountWithIncome(ctx, 80_000)

	_, err := s.Services.Investment.ConvertAccount(ctx, user.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets:        []domain.InvestmentAssetInput{cdbInput("CDB A", 60_000), cdbInput("CDB B", 40_000)},
		AdjustBalance: true,
	})
	s.Require().NoError(err)

	// R$ 200 difference split 60/40 between the assets.
	s.Equal(int64(100_000), s.accumulatedBalance(ctx, user.ID, account.ID))
	assets := s.convertedAssets(ctx, user.ID, account.ID)
	s.Require().Len(assets, 2)
	for name, expected := range map[string]struct{ initial, appreciation, position int64 }{
		"CDB A": {48_000, 12_000, 60_000},
		"CDB B": {32_000, 8_000, 40_000},
	} {
		a := assets[name]
		s.Require().NotNil(a, name)
		s.Equal(expected.initial, a.InitialBalance, name)
		s.Equal(expected.appreciation, a.Summary.Appreciation, name)
		s.Equal(int64(0), a.Summary.Depreciation, name)
		s.Equal(expected.position, a.Summary.CurrentBalance, name)

		movements, err := s.Services.Investment.ListMovements(ctx, user.ID, a.ID)
		s.Require().NoError(err)
		s.Require().Len(movements, 1, name)
		s.Equal(domain.InvestmentMovementKindAppreciation, movements[0].Kind)
		s.Equal("Ajuste de saldo - "+name, movements[0].Description)
	}
}

func (s *InvestmentServiceWithDBSuite) TestConvertAccount_AdjustBalance_DepreciationWhenAssetsBelowBalance() {
	ctx := context.Background()
	user, account := s.accountWithIncome(ctx, 80_000)

	_, err := s.Services.Investment.ConvertAccount(ctx, user.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets:        []domain.InvestmentAssetInput{cdbInput("CDB A", 30_000), cdbInput("CDB B", 20_000)},
		AdjustBalance: true,
	})
	s.Require().NoError(err)

	s.Equal(int64(50_000), s.accumulatedBalance(ctx, user.ID, account.ID))
	assets := s.convertedAssets(ctx, user.ID, account.ID)
	for name, expected := range map[string]struct{ initial, depreciation, position int64 }{
		"CDB A": {48_000, 18_000, 30_000},
		"CDB B": {32_000, 12_000, 20_000},
	} {
		a := assets[name]
		s.Require().NotNil(a, name)
		s.Equal(expected.initial, a.InitialBalance, name)
		s.Equal(expected.depreciation, a.Summary.Depreciation, name)
		s.Equal(int64(0), a.Summary.Appreciation, name)
		s.Equal(expected.position, a.Summary.CurrentBalance, name)
	}
}

func (s *InvestmentServiceWithDBSuite) TestConvertAccount_AdjustBalance_NoMovementWhenBalancesMatch() {
	ctx := context.Background()
	user, account := s.accountWithIncome(ctx, 80_000)

	_, err := s.Services.Investment.ConvertAccount(ctx, user.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets:        []domain.InvestmentAssetInput{cdbInput("CDB", 80_000)},
		AdjustBalance: true,
	})
	s.Require().NoError(err)

	s.Equal(int64(80_000), s.accumulatedBalance(ctx, user.ID, account.ID))
	asset := s.convertedAssets(ctx, user.ID, account.ID)["CDB"]
	s.Require().NotNil(asset)
	s.Equal(int64(80_000), asset.InitialBalance)
	movements, err := s.Services.Investment.ListMovements(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Empty(movements)
}

func (s *InvestmentServiceWithDBSuite) TestConvertAccount_RejectsConnectionAccount() {
	ctx := context.Background()
	user1, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	user2, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	conn, err := s.createAcceptedTestUserConnection(ctx, user1.ID, user2.ID, 50)
	s.Require().NoError(err)

	_, err = s.Services.Investment.ConvertAccount(ctx, user1.ID, conn.FromAccountID, &domain.ConvertToInvestmentAccountRequest{
		Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 1)},
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentConnectionAccountNotAllowed)
}

func (s *InvestmentServiceWithDBSuite) TestMovements_UpdateSummaryAndBalances() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	checking, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)

	account, err := s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name:   "Corretora",
		Assets: []domain.InvestmentAssetInput{{Name: "PETR4", AssetType: domain.InvestmentAssetTypeStock, CurrentBalance: 10_000, Quantity: 10}},
	})
	s.Require().NoError(err)
	assets, err := s.Services.Investment.ListAssets(ctx, user.ID, &account.ID)
	s.Require().NoError(err)
	asset := assets[0]

	// Aporte: transfer from checking into the investment account.
	contribution, err := s.Services.Investment.CreateMovement(ctx, user.ID, asset.ID, &domain.CreateInvestmentMovementRequest{
		Kind:      domain.InvestmentMovementKindContribution,
		Amount:    5_000,
		Date:      today(),
		AccountID: &checking.ID,
		Quantity:  lo.ToPtr(5.0),
	})
	s.Require().NoError(err)
	s.Equal("Aporte - PETR4", contribution.Description)
	s.Equal(checking.ID, lo.FromPtr(contribution.CounterpartAccountID))

	tx, err := s.TransactionRepository.SearchOne(ctx, domain.TransactionFilter{IDs: []int{contribution.TransactionID}})
	s.Require().NoError(err)
	s.Equal(domain.TransactionTypeTransfer, tx.Type)
	s.Equal(checking.ID, tx.AccountID)

	// Valorização / desvalorização / dividendos.
	for _, m := range []struct {
		kind   domain.InvestmentMovementKind
		amount int64
	}{
		{domain.InvestmentMovementKindAppreciation, 2_000},
		{domain.InvestmentMovementKindDepreciation, 500},
		{domain.InvestmentMovementKindDividend, 300},
	} {
		_, err := s.Services.Investment.CreateMovement(ctx, user.ID, asset.ID, &domain.CreateInvestmentMovementRequest{
			Kind: m.kind, Amount: m.amount, Date: today(),
		})
		s.Require().NoError(err, m.kind)
	}

	// Resgate: transfer back to checking.
	withdrawal, err := s.Services.Investment.CreateMovement(ctx, user.ID, asset.ID, &domain.CreateInvestmentMovementRequest{
		Kind:      domain.InvestmentMovementKindWithdrawal,
		Amount:    1_000,
		Date:      today(),
		AccountID: &checking.ID,
		Quantity:  lo.ToPtr(1.0),
	})
	s.Require().NoError(err)
	s.Equal(checking.ID, lo.FromPtr(withdrawal.CounterpartAccountID))

	got := s.assetByID(ctx, user.ID, asset.ID).Summary
	s.Equal(int64(5_000), got.Contributions)
	s.Equal(int64(1_000), got.Withdrawals)
	s.Equal(int64(2_000), got.Appreciation)
	s.Equal(int64(500), got.Depreciation)
	s.Equal(int64(300), got.Dividends)
	// 10_000 + 5_000 + 2_000 - 500 - 1_000; dividends stay as cash.
	s.Equal(int64(15_500), got.CurrentBalance)
	s.InDelta(14, got.Quantity, 1e-9)

	// Investment account = position + dividend cash; checking = -5_000 + 1_000.
	s.Equal(int64(15_800), s.accumulatedBalance(ctx, user.ID, account.ID))
	s.Equal(int64(-4_000), s.accumulatedBalance(ctx, user.ID, checking.ID))

	// Income/expense movements fall back to a single "Investimentos" category.
	cats, err := s.Services.Category.Search(ctx, domain.CategorySearchOptions{
		UserIDs: []int{user.ID},
		Name:    lo.ToPtr(DefaultInvestmentCategoryName),
	})
	s.Require().NoError(err)
	s.Len(cats, 1)

	movements, err := s.Services.Investment.ListMovements(ctx, user.ID, asset.ID)
	s.Require().NoError(err)
	s.Len(movements, 5)

	// The account's "type" column must not make transaction filters ambiguous.
	now := time.Now()
	incomes, err := s.Services.Transaction.Search(ctx, user.ID, domain.Period{Month: int(now.Month()), Year: now.Year()}, domain.TransactionFilter{
		Types: []domain.TransactionType{domain.TransactionTypeIncome},
	})
	s.Require().NoError(err)
	s.Len(incomes, 2)

	// Deleting a movement removes its transaction and its effect on the summary.
	s.Require().NoError(s.Services.Investment.DeleteMovement(ctx, user.ID, contribution.ID))
	got = s.assetByID(ctx, user.ID, asset.ID).Summary
	s.Equal(int64(0), got.Contributions)
	s.Equal(int64(10_500), got.CurrentBalance)
	s.InDelta(9, got.Quantity, 1e-9)
	s.Equal(int64(1_000), s.accumulatedBalance(ctx, user.ID, checking.ID))
}

func (s *InvestmentServiceWithDBSuite) TestCreateMovement_Validation() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	account, err := s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name: "Corretora", Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 1_000)},
	})
	s.Require().NoError(err)
	assets, err := s.Services.Investment.ListAssets(ctx, user.ID, &account.ID)
	s.Require().NoError(err)
	assetID := assets[0].ID

	_, err = s.Services.Investment.CreateMovement(ctx, user.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: "bogus", Amount: 1, Date: today(),
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentInvalidMovementKind)

	_, err = s.Services.Investment.CreateMovement(ctx, user.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindContribution, Amount: 1, Date: today(),
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentCounterpartAccountRequired)

	_, err = s.Services.Investment.CreateMovement(ctx, user.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindContribution, Amount: 1, Date: today(), AccountID: &account.ID,
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentInvalidCounterpartAccount)

	_, err = s.Services.Investment.CreateMovement(ctx, user.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindDividend, Amount: 1, Date: today(), Quantity: lo.ToPtr(1.0),
	})
	s.ErrorIs(err, pkgErrors.ErrInvestmentQuantityNotAllowed)

	_, err = s.Services.Investment.CreateMovement(ctx, user.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindDividend, Amount: 0, Date: today(),
	})
	s.Require().Error(err)

	movements, err := s.Services.Investment.ListMovements(ctx, user.ID, assetID)
	s.Require().NoError(err)
	s.Empty(movements)
}

func (s *InvestmentServiceWithDBSuite) TestCreateAsset_AddToAccountBalance() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	account, err := s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name: "Corretora", Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 1_000)},
	})
	s.Require().NoError(err)

	added, err := s.Services.Investment.CreateAsset(ctx, user.ID, account.ID, cdbInput("LCI", 2_000), true)
	s.Require().NoError(err)
	s.Equal(int64(2_000), added.Summary.CurrentBalance)
	s.Equal(int64(3_000), s.accumulatedBalance(ctx, user.ID, account.ID))

	_, err = s.Services.Investment.CreateAsset(ctx, user.ID, account.ID, cdbInput("LCA", 500), false)
	s.Require().NoError(err)
	s.Equal(int64(3_000), s.accumulatedBalance(ctx, user.ID, account.ID))

	_, err = s.Services.Investment.CreateAsset(ctx, user.ID, account.ID, cdbInput("lci", 1), false)
	s.ErrorIs(err, pkgErrors.ErrInvestmentAssetDuplicateName)

	checking, err := s.createTestAccount(ctx, user)
	s.Require().NoError(err)
	_, err = s.Services.Investment.CreateAsset(ctx, user.ID, checking.ID, cdbInput("X", 1), false)
	s.ErrorIs(err, pkgErrors.ErrInvestmentAccountNotInvestment)
}

func (s *InvestmentServiceWithDBSuite) TestUpdateAndDeleteAsset_KeepsTransactions() {
	ctx := context.Background()
	user, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	account, err := s.Services.Investment.CreateAccount(ctx, user.ID, &domain.CreateInvestmentAccountRequest{
		Name: "Corretora", Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 1_000)},
	})
	s.Require().NoError(err)
	assets, err := s.Services.Investment.ListAssets(ctx, user.ID, &account.ID)
	s.Require().NoError(err)
	asset := assets[0]

	updated, err := s.Services.Investment.UpdateAsset(ctx, user.ID, asset.ID, domain.InvestmentAssetInput{
		Name: "CDB 120% CDI", AssetType: domain.InvestmentAssetTypeCDB, Broker: lo.ToPtr("  "), CurrentBalance: 1_200, Quantity: 2,
	})
	s.Require().NoError(err)
	s.Equal("CDB 120% CDI", updated.Name)
	s.Nil(updated.Broker)
	s.Equal(int64(1_200), updated.Summary.CurrentBalance)

	movement, err := s.Services.Investment.CreateMovement(ctx, user.ID, asset.ID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindAppreciation, Amount: 100, Date: today(),
	})
	s.Require().NoError(err)

	s.Require().NoError(s.Services.Investment.DeleteAsset(ctx, user.ID, asset.ID))
	remaining, err := s.Services.Investment.ListAssets(ctx, user.ID, &account.ID)
	s.Require().NoError(err)
	s.Empty(remaining)

	tx, err := s.TransactionRepository.SearchOne(ctx, domain.TransactionFilter{IDs: []int{movement.TransactionID}})
	s.Require().NoError(err)
	s.Require().NotNil(tx)
	s.Equal(int64(100), tx.Amount)
}

func (s *InvestmentServiceWithDBSuite) TestOwnership_OtherUsersAssetsReadAsNotFound() {
	ctx := context.Background()
	owner, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	intruder, err := s.createTestUser(ctx)
	s.Require().NoError(err)
	intruderChecking, err := s.createTestAccount(ctx, intruder)
	s.Require().NoError(err)

	account, err := s.Services.Investment.CreateAccount(ctx, owner.ID, &domain.CreateInvestmentAccountRequest{
		Name: "Corretora", Assets: []domain.InvestmentAssetInput{cdbInput("CDB", 1_000)},
	})
	s.Require().NoError(err)
	assets, err := s.Services.Investment.ListAssets(ctx, owner.ID, &account.ID)
	s.Require().NoError(err)
	assetID := assets[0].ID

	movement, err := s.Services.Investment.CreateMovement(ctx, owner.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindDividend, Amount: 10, Date: today(),
	})
	s.Require().NoError(err)

	intruderAssets, err := s.Services.Investment.ListAssets(ctx, intruder.ID, &account.ID)
	s.Require().NoError(err)
	s.Empty(intruderAssets)

	_, err = s.Services.Investment.UpdateAsset(ctx, intruder.ID, assetID, cdbInput("Hack", 1))
	s.True(pkgErrors.IsNotFound(err))
	s.True(pkgErrors.IsNotFound(s.Services.Investment.DeleteAsset(ctx, intruder.ID, assetID)))
	_, err = s.Services.Investment.ListMovements(ctx, intruder.ID, assetID)
	s.True(pkgErrors.IsNotFound(err))
	_, err = s.Services.Investment.CreateMovement(ctx, intruder.ID, assetID, &domain.CreateInvestmentMovementRequest{
		Kind: domain.InvestmentMovementKindContribution, Amount: 10, Date: today(), AccountID: &intruderChecking.ID,
	})
	s.True(pkgErrors.IsNotFound(err))
	s.True(pkgErrors.IsNotFound(s.Services.Investment.DeleteMovement(ctx, intruder.ID, movement.ID)))
	_, err = s.Services.Investment.CreateAsset(ctx, intruder.ID, account.ID, cdbInput("X", 1), false)
	s.True(pkgErrors.IsNotFound(err))
	_, err = s.Services.Investment.ConvertAccount(ctx, intruder.ID, account.ID, &domain.ConvertToInvestmentAccountRequest{
		Assets: []domain.InvestmentAssetInput{cdbInput("X", 1)},
	})
	s.True(pkgErrors.IsNotFound(err))
}
