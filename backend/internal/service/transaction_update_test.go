package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/finance_app/backend/internal/domain"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
)

type TransactionUpdateWithDBTestSuite struct {
	ServiceTestWithDBSuite
}

func (suite *TransactionUpdateWithDBTestSuite) TestUpdateOwnExpense() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	category2, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	tag, err := suite.createTestTag(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test tag: %v", err)
	}

	tag2, err := suite.createTestTag(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test tag: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{*tag},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	suite.Assert().NotNil(transaction)
	transactionID := t.ID

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		CategoryID:      lo.ToPtr(category2.ID),
		Tags:            []domain.Tag{*tag2},
		Date:            lo.ToPtr(domain.Date{Time: d.AddDate(0, 0, 1)}),
		Description:     lo.ToPtr("Test transaction updated"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	suite.Assert().NotNil(t)
	suite.Assert().NoError(err)
	suite.Assert().Equal(int64(200), t.Amount)
	suite.Assert().Equal(domain.TransactionTypeIncome, t.Type)
	suite.Assert().Equal(domain.OperationTypeCredit, t.OperationType)
	suite.Assert().Equal(account2.ID, t.AccountID)
	suite.Assert().Equal(category2.ID, lo.FromPtr(t.CategoryID))

	suite.Assert().Len(t.Tags, 1)
	suite.Assert().Equal(tag2.ID, t.Tags[0].ID)

	suite.Assert().Equal(d.AddDate(0, 0, 1), t.Date)
	suite.Assert().Equal("Test transaction updated", t.Description)
	suite.Assert().Equal(user.ID, t.UserID)
	suite.Assert().Equal(user.ID, lo.FromPtr(t.OriginalUserID))
}

func (suite *TransactionUpdateWithDBTestSuite) TestBlockUpdatesOnOtherUsersTransactions() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user 1: %v", err)
	}

	user2, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user 2: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	suite.Assert().NotNil(transaction)
	transactionID := t.ID

	err = suite.Services.Transaction.Update(ctx, transactionID, user2.ID, &domain.TransactionUpdateRequest{
		Description: lo.ToPtr("Test transaction updated"),
	})
	suite.Assert().Error(err)
	suite.Assert().True(pkgErrors.IsNotFound(err))
}

// expense/income	FALSE	expense/income	nil	-	- update description, amount, category, account if informed
func (suite *TransactionUpdateWithDBTestSuite) TestScenario1_OwnExpenseToOwnIncome() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         100,
		Type:           domain.TransactionTypeExpense,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		CategoryID:     lo.ToPtr(category.ID),
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
	})

	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category2, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		CategoryID:      lo.ToPtr(category2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 2"}},
		Date:            lo.ToPtr(domain.Date{Time: d.AddDate(0, 0, 1)}),
		Description:     lo.ToPtr("Test transaction updated"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeIncome,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               account2.ID,
		CategoryID:              lo.ToPtr(category2.ID),
		Date:                    d.AddDate(0, 0, 1),
		Description:             "Test transaction updated",
		Tags:                    []domain.Tag{{Name: "Test tag 2"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
	})

}

// expense/income	FALSE	expense/income	not nil	-
//   - update description, amount, category, account if informed
//   - create linked transactions with inverted type using the split_settings property
func (suite *TransactionUpdateWithDBTestSuite) TestScenario2_OwnExpenseToOwnIncomeWithLinkedTransactions() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         100,
		Type:           domain.TransactionTypeExpense,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		CategoryID:     lo.ToPtr(category.ID),
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
	})

	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category2, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	user2, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	userConnection, err := suite.createAcceptedTestUserConnection(ctx, user.ID, user2.ID, 50)
	if err != nil {
		suite.T().Fatalf("Failed to create accepted test user connection: %v", err)
	}

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		CategoryID:      lo.ToPtr(category2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 2"}},
		Date:            lo.ToPtr(domain.Date{Time: d.AddDate(0, 0, 1)}),
		Description:     lo.ToPtr("Test transaction updated"),
		SplitSettings: []domain.SplitSettings{
			{
				ConnectionID: userConnection.ID,
				Percentage:   lo.ToPtr(50),
			},
		},
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeIncome,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               account2.ID,
		CategoryID:              lo.ToPtr(category2.ID),
		Date:                    d.AddDate(0, 0, 1),
		Description:             "Test transaction updated",
		Tags:                    []domain.Tag{{Name: "Test tag 2"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  100,
				Type:                    domain.TransactionTypeIncome,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               userConnection.ToAccountID,
				CategoryID:              nil,
				Date:                    d.AddDate(0, 0, 1),
				Description:             "Test transaction updated",
				Tags:                    []domain.Tag{},
				UserID:                  user2.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})
}

// expense/income	TRUE	expense/income	nil	-
//   - update description, amount, category, account if informed
//   - delete all linked_transactions that have transaction_id = transaction.id
func (suite *TransactionUpdateWithDBTestSuite) TestScenario3_OwnExpenseWithLinkedTransactionsToOwnIncomeWithoutSplit() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	user2, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	userConnection, err := suite.createAcceptedTestUserConnection(ctx, user.ID, user2.ID, 50)
	if err != nil {
		suite.T().Fatalf("Failed to create accepted test user connection: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}},
		SplitSettings: []domain.SplitSettings{
			{
				ConnectionID: userConnection.ID,
				Percentage:   lo.ToPtr(50),
			},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         100,
		Type:           domain.TransactionTypeExpense,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		CategoryID:     lo.ToPtr(category.ID),
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  50,
				Type:                    domain.TransactionTypeExpense,
				OperationType:           domain.OperationTypeDebit,
				AccountID:               userConnection.ToAccountID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{},
				UserID:                  user2.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category2, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		CategoryID:      lo.ToPtr(category2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 2"}},
		Date:            lo.ToPtr(domain.Date{Time: d.AddDate(0, 0, 1)}),
		Description:     lo.ToPtr("Test transaction updated"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeIncome,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               account2.ID,
		CategoryID:              lo.ToPtr(category2.ID),
		Date:                    d.AddDate(0, 0, 1),
		Description:             "Test transaction updated",
		Tags:                    []domain.Tag{{Name: "Test tag 2"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions:      []domain.Transaction{},
	})
}

// expense/income	TRUE	expense/income	not nil
// - update description, amount, category, account if informed
// - change the original transaction_type to income and the linked_transactions to expense
// - check if some linked_transaction need to be created/deleted/updated based on split_settings property"
func (suite *TransactionUpdateWithDBTestSuite) TestScenario4_OwnExpenseWithLinkedTransactionsToOwnIncomeWithSplit() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)
	user2, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userConnection, err := suite.createAcceptedTestUserConnection(ctx, user.ID, user2.ID, 50)
	suite.Require().NoError(err)
	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}},
		SplitSettings: []domain.SplitSettings{
			{
				ConnectionID: userConnection.ID,
				Percentage:   lo.ToPtr(50),
			},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         100,
		Type:           domain.TransactionTypeExpense,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		CategoryID:     lo.ToPtr(category.ID),
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  50,
				Type:                    domain.TransactionTypeExpense,
				OperationType:           domain.OperationTypeDebit,
				AccountID:               userConnection.ToAccountID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{},
				UserID:                  user2.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category2, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	user3, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	userConnection2, err := suite.createAcceptedTestUserConnection(ctx, user.ID, user3.ID, 50)
	if err != nil {
		suite.T().Fatalf("Failed to create accepted test user connection: %v", err)
	}

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		CategoryID:      lo.ToPtr(category2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 2"}},
		Date:            lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:     lo.ToPtr("Test transaction updated"),
		SplitSettings: []domain.SplitSettings{
			{
				ConnectionID: userConnection.ID,
				Amount:       lo.ToPtr(int64(75)),
			},
			{
				ConnectionID: userConnection2.ID,
				Percentage:   lo.ToPtr(50),
			},
		},
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeIncome,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               account2.ID,
		CategoryID:              lo.ToPtr(category2.ID),
		Date:                    expectedDate,
		Description:             "Test transaction updated",
		Tags:                    []domain.Tag{{Name: "Test tag 2"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  75,
				Type:                    domain.TransactionTypeIncome,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               userConnection.ToAccountID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated",
				Tags:                    []domain.Tag{},
				UserID:                  user2.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
			{
				Amount:                  100,
				Type:                    domain.TransactionTypeIncome,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               userConnection2.ToAccountID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated",
				Tags:                    []domain.Tag{},
				UserID:                  user3.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})
}

// expense/income without linked transactions to transfer to same user
//   - change the original transaction_type to transfer and operation_type = 'debit'
//   - create a transaction with account_id = destination_account.id with type transfer and operation_type = 'credit' with the same amount of the original transaction"
func (suite *TransactionUpdateWithDBTestSuite) TestScenario5_OwnExpenseToOwnTransfer() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	d := now()

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          5850 * 100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         5850 * 100,
		Type:           domain.TransactionTypeExpense,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		CategoryID:     lo.ToPtr(category.ID),
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
	})

	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(int64(200)),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		AccountID:            lo.ToPtr(account.ID),
		DestinationAccountID: lo.ToPtr(account2.ID),
		Tags:                 []domain.Tag{{Name: "Test tag 4"}},
		Date:                 lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:          lo.ToPtr("Test transaction updated to transfer"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeTransfer,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to transfer",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  200,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to transfer",
				Tags:                    []domain.Tag{{Name: "Test tag 4"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})
}

// expense/income with linked transactions to transfer to same user
//   - change the original transaction_type to transfer and operation_type = 'debit'
//   - delete all linked_transactions and remove the link
//   - create a linked transaction with account_id = destination_account.id with type transfer and operation_type = 'credit' with the same amount of the original transaction"
func (suite *TransactionUpdateWithDBTestSuite) TestScenario6_OwnExpenseWithLinkedTransactionsToOwnTransfer() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	connections, err := suite.createManyConnections(ctx, user.ID, 9)
	if err != nil {
		suite.T().Fatalf("Failed to create many connections: %v", err)
	}

	d := now()

	percentage := 10
	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          amount,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		SplitSettings: lo.Map(connections, func(connection *domain.UserConnection, _ int) domain.SplitSettings {
			return domain.SplitSettings{
				ConnectionID: connection.ID,
				Percentage:   lo.ToPtr(percentage),
			}
		}),
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	// Build expected linked transactions: only toTx (partner users) for shared expenses
	expectedLinkedTxsOwn := make([]domain.Transaction, 0, len(connections))
	for _, connection := range connections {
		expectedLinkedTxsOwn = append(expectedLinkedTxsOwn, domain.Transaction{
			Amount:                  int64(float64(amount) * float64(percentage) / 100),
			Type:                    domain.TransactionTypeExpense,
			OperationType:           domain.OperationTypeDebit,
			AccountID:               connection.ToAccountID,
			CategoryID:              nil,
			Date:                    d,
			Description:             "Test transaction",
			Tags:                    []domain.Tag{},
			UserID:                  connection.ToUserID,
			OriginalUserID:          lo.ToPtr(user.ID),
			TransactionRecurrenceID: nil,
			InstallmentNumber:       nil,
			LinkedTransactions:      []domain.Transaction{},
		})
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:             amount,
		Type:               domain.TransactionTypeExpense,
		OperationType:      domain.OperationTypeDebit,
		AccountID:          account.ID,
		CategoryID:         lo.ToPtr(category.ID),
		Date:               d,
		Description:        "Test transaction",
		Tags:               []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:             user.ID,
		OriginalUserID:     lo.ToPtr(user.ID),
		LinkedTransactions: expectedLinkedTxsOwn,
	})

	ltIDs := lo.Map(t.LinkedTransactions, func(lt domain.Transaction, _ int) int {
		return lt.ID
	})
	transactionID := t.ID

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(int64(200)),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		AccountID:            lo.ToPtr(account.ID),
		DestinationAccountID: lo.ToPtr(account2.ID),
		Tags:                 []domain.Tag{{Name: "Test tag 4"}},
		Date:                 lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:          lo.ToPtr("Test transaction updated to transfer"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeTransfer,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to transfer",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  200,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to transfer",
				Tags:                    []domain.Tag{{Name: "Test tag 4"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	ts, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: ltIDs,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transactions: %v", err)
	}

	suite.Assert().Len(ts, 0, "should delete all linked transactions")

}

// expense/income with linked transactions to transfer to different user
//   - change the original transaction_type to transfer and operation_type = 'debit'
//   - delete all linked_transactions and remove the link
//   - create a linked transaction with account_id = destination_account.id with type transfer and operation_type = 'credit' with the same amount of the original transaction"
func (suite *TransactionUpdateWithDBTestSuite) TestScenario6_OwnExpenseWithLinkedTransactionsToTransferToDifferentUser() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	category, err := suite.createTestCategory(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test category: %v", err)
	}

	connections, err := suite.createManyConnections(ctx, user.ID, 9)
	if err != nil {
		suite.T().Fatalf("Failed to create many connections: %v", err)
	}

	d := now()

	percentage := 10
	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          amount,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		Tags:            []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		SplitSettings: lo.Map(connections, func(connection *domain.UserConnection, _ int) domain.SplitSettings {
			return domain.SplitSettings{
				ConnectionID: connection.ID,
				Percentage:   lo.ToPtr(percentage),
			}
		}),
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 1 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	// Build expected linked transactions: only toTx (partner users) for shared expenses
	expectedLinkedTxsDiff := make([]domain.Transaction, 0, len(connections))
	for _, connection := range connections {
		expectedLinkedTxsDiff = append(expectedLinkedTxsDiff, domain.Transaction{
			Amount:                  int64(float64(amount) * float64(percentage) / 100),
			Type:                    domain.TransactionTypeExpense,
			OperationType:           domain.OperationTypeDebit,
			AccountID:               connection.ToAccountID,
			CategoryID:              nil,
			Date:                    d,
			Description:             "Test transaction",
			Tags:                    []domain.Tag{},
			UserID:                  connection.ToUserID,
			OriginalUserID:          lo.ToPtr(user.ID),
			TransactionRecurrenceID: nil,
			InstallmentNumber:       nil,
			LinkedTransactions:      []domain.Transaction{},
		})
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:             amount,
		Type:               domain.TransactionTypeExpense,
		OperationType:      domain.OperationTypeDebit,
		AccountID:          account.ID,
		CategoryID:         lo.ToPtr(category.ID),
		Date:               d,
		Description:        "Test transaction",
		Tags:               []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:             user.ID,
		OriginalUserID:     lo.ToPtr(user.ID),
		LinkedTransactions: expectedLinkedTxsDiff,
	})

	ltIDs := lo.Map(t.LinkedTransactions, func(lt domain.Transaction, _ int) int {
		return lt.ID
	})
	transactionID := t.ID

	destination := connections[0]

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(int64(200)),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		AccountID:            lo.ToPtr(account.ID),
		DestinationAccountID: lo.ToPtr(destination.ToAccountID),
		Tags:                 []domain.Tag{{Name: "Test tag 4"}},
		Date:                 lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:          lo.ToPtr("Test transaction updated to transfer"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      transactionID,
		Amount:                  200,
		Type:                    domain.TransactionTypeTransfer,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to transfer",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  200,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               destination.FromAccountID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to transfer",
				Tags:                    []domain.Tag{{Name: "Test tag 4"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
			{
				Amount:                  200,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               destination.ToAccountID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to transfer",
				Tags:                    []domain.Tag{},
				UserID:                  destination.ToUserID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	ts, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: ltIDs,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transactions: %v", err)
	}

	suite.Assert().Len(ts, 0, "should delete all linked transactions")

}

func (suite *TransactionUpdateWithDBTestSuite) TestScenario7_OwnTransfer() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	d := now()

	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:            account.ID,
		TransactionType:      domain.TransactionTypeTransfer,
		DestinationAccountID: lo.ToPtr(account2.ID),
		Amount:               amount,
		Date:                 domain.Date{Time: d},
		Description:          "Test transaction",
		Tags:                 []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 2 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         amount,
		Type:           domain.TransactionTypeTransfer,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  amount,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	expectedDate := d.AddDate(0, 0, 1)

	account3, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	err = suite.Services.Transaction.Update(ctx, t.ID, user.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(int64(200)),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		AccountID:            lo.ToPtr(account2.ID),
		DestinationAccountID: lo.ToPtr(account3.ID),
		Tags:                 []domain.Tag{{Name: "Test tag 4"}},
		Date:                 lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:          lo.ToPtr("Test transaction updated to transfer"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{t.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      t.ID,
		Amount:                  200,
		Type:                    domain.TransactionTypeTransfer,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account2.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to transfer",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  200,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account3.ID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to transfer",
				Tags:                    []domain.Tag{{Name: "Test tag 4"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

}

func (suite *TransactionUpdateWithDBTestSuite) TestScenario8_OwnTransferToOwnExpense() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	d := now()

	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:            account.ID,
		TransactionType:      domain.TransactionTypeTransfer,
		DestinationAccountID: lo.ToPtr(account2.ID),
		Amount:               amount,
		Date:                 domain.Date{Time: d},
		Description:          "Test transaction",
		Tags:                 []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 2 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         amount,
		Type:           domain.TransactionTypeTransfer,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  amount,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, t.ID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeExpense),
		AccountID:       lo.ToPtr(account2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 4"}},
		Date:            lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:     lo.ToPtr("Test transaction updated to expense"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{t.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      t.ID,
		Amount:                  200,
		Type:                    domain.TransactionTypeExpense,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account2.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to expense",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions:      []domain.Transaction{},
	})

}

func (suite *TransactionUpdateWithDBTestSuite) TestScenario8_OwnTransferToOwnIncome() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	d := now()

	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:            account.ID,
		TransactionType:      domain.TransactionTypeTransfer,
		DestinationAccountID: lo.ToPtr(account2.ID),
		Amount:               amount,
		Date:                 domain.Date{Time: d},
		Description:          "Test transaction",
		Tags:                 []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 2 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         amount,
		Type:           domain.TransactionTypeTransfer,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  amount,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	expectedDate := d.AddDate(0, 0, 1)

	err = suite.Services.Transaction.Update(ctx, t.ID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		AccountID:       lo.ToPtr(account2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 4"}},
		Date:            lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:     lo.ToPtr("Test transaction updated to income"),
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{t.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      t.ID,
		Amount:                  200,
		Type:                    domain.TransactionTypeIncome,
		OperationType:           domain.OperationTypeCredit,
		AccountID:               account2.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to income",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions:      []domain.Transaction{},
	})

}

func (suite *TransactionUpdateWithDBTestSuite) TestScenario9_OwnTransferToSplitExpense() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	account, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	account2, err := suite.createTestAccount(ctx, user)
	if err != nil {
		suite.T().Fatalf("Failed to create test account: %v", err)
	}

	d := now()

	amount := int64(5850 * 100)

	transaction := domain.TransactionCreateRequest{
		AccountID:            account.ID,
		TransactionType:      domain.TransactionTypeTransfer,
		DestinationAccountID: lo.ToPtr(account2.ID),
		Amount:               amount,
		Date:                 domain.Date{Time: d},
		Description:          "Test transaction",
		Tags:                 []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
	}

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &transaction)
	if err != nil {
		suite.T().Fatalf("Failed to create transaction: %v", err)
	}

	transactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	if len(transactions) != 2 {
		suite.T().Fatalf("Expected 1 transactions, got %d", len(transactions))
	}

	t := transactions[0]

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		Amount:         amount,
		Type:           domain.TransactionTypeTransfer,
		OperationType:  domain.OperationTypeDebit,
		AccountID:      account.ID,
		Date:           d,
		Description:    "Test transaction",
		Tags:           []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
		UserID:         user.ID,
		OriginalUserID: lo.ToPtr(user.ID),
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  amount,
				Type:                    domain.TransactionTypeTransfer,
				OperationType:           domain.OperationTypeCredit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    d,
				Description:             "Test transaction",
				Tags:                    []domain.Tag{{Name: "Test tag"}, {Name: "Test tag 1"}, {Name: "Test tag 2"}},
				UserID:                  user.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
			},
		},
	})

	expectedDate := d.AddDate(0, 0, 1)

	user2, err := suite.createTestUser(ctx)
	if err != nil {
		suite.T().Fatalf("Failed to create test user: %v", err)
	}

	userConnection, err := suite.createAcceptedTestUserConnection(ctx, user.ID, user2.ID, 50)
	if err != nil {
		suite.T().Fatalf("Failed to create accepted test user connection: %v", err)
	}

	err = suite.Services.Transaction.Update(ctx, t.ID, user.ID, &domain.TransactionUpdateRequest{
		Amount:          lo.ToPtr(int64(200)),
		TransactionType: lo.ToPtr(domain.TransactionTypeExpense),
		AccountID:       lo.ToPtr(account2.ID),
		Tags:            []domain.Tag{{Name: "Test tag 4"}},
		Date:            lo.ToPtr(domain.Date{Time: expectedDate}),
		Description:     lo.ToPtr("Test transaction updated to expense"),
		SplitSettings: []domain.SplitSettings{
			{
				ConnectionID: userConnection.ID,
				Percentage:   lo.ToPtr(10),
			},
		},
	})
	if err != nil {
		suite.T().Fatalf("Failed to update transaction: %v", err)
	}

	t, err = suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{t.ID},
	})
	if err != nil {
		suite.T().Fatalf("Failed to get transaction: %v", err)
	}

	assertTransaction(&suite.ServiceTestWithDBSuite, t, &domain.Transaction{
		ID:                      t.ID,
		Amount:                  200,
		Type:                    domain.TransactionTypeExpense,
		OperationType:           domain.OperationTypeDebit,
		AccountID:               account2.ID,
		CategoryID:              nil,
		Date:                    expectedDate,
		Description:             "Test transaction updated to expense",
		Tags:                    []domain.Tag{{Name: "Test tag 4"}},
		UserID:                  user.ID,
		OriginalUserID:          lo.ToPtr(user.ID),
		TransactionRecurrenceID: nil,
		LinkedTransactions: []domain.Transaction{
			{
				Amount:                  20,
				Type:                    domain.TransactionTypeExpense,
				OperationType:           domain.OperationTypeDebit,
				AccountID:               account2.ID,
				CategoryID:              nil,
				Date:                    expectedDate,
				Description:             "Test transaction updated to expense",
				UserID:                  user2.ID,
				OriginalUserID:          lo.ToPtr(user.ID),
				TransactionRecurrenceID: nil,
				InstallmentNumber:       nil,
				LinkedTransactions:      []domain.Transaction{},
				Tags:                    []domain.Tag{},
			},
		},
	})

}

// TestInstallmentScenario1: transação sem recorrência e sem compartilhamento -> transação com recorrência sem compartilhamento
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario1_NoRecurrenceNoSplitToWithRecurrenceNoSplit() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	suite.Require().NoError(err)
	suite.Require().Nil(t.TransactionRecurrenceID)

	transactionID := t.ID

	err = suite.Services.Transaction.Update(ctx, transactionID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	updatedT, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{transactionID},
	})
	suite.Require().NoError(err)
	suite.Require().NotNil(updatedT.TransactionRecurrenceID, "original transaction should now have a recurrence ID")
	suite.Require().NotNil(updatedT.InstallmentNumber, "original transaction should now have an installment number")
	suite.Assert().Equal(1, lo.FromPtr(updatedT.InstallmentNumber))

	installments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{*updatedT.TransactionRecurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installments, 3, "should have 3 installments after adding recurrence")

	for i, inst := range installments {
		suite.Assert().Equal(i+1, lo.FromPtr(inst.InstallmentNumber), "installment_number[%d]", i)
		suite.Assert().Equal(int64(100), inst.Amount, "amount[%d]", i)
		suite.Assert().Equal(domain.TransactionTypeExpense, inst.Type, "type[%d]", i)
		suite.Assert().Equal(account.ID, inst.AccountID, "account_id[%d]", i)
		suite.Assert().Equal(user.ID, inst.UserID, "user_id[%d]", i)
		suite.Assert().Len(inst.LinkedTransactions, 0, "should have no linked transactions[%d]", i)
	}

	suite.Assert().Equal(d, installments[0].Date, "installment 1 date should be original date")
}

// TestInstallmentScenario2: transação com recorrência e sem compartilhamento -> transação sem recorrência sem compartilhamento
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario2_WithRecurrenceNoSplitToNoRecurrenceNoSplit() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3, "should have 3 installments before update")

	firstInstallment := installmentsBefore[0]
	recurrenceID := lo.FromPtr(firstInstallment.TransactionRecurrenceID)

	// Update first installment removing recurrence, propagation=all
	err = suite.Services.Transaction.Update(ctx, firstInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:  nil,
	})
	suite.Require().NoError(err)

	// After removing recurrence, no transactions should be linked to old recurrence
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 0, "no transactions should remain linked to the deleted recurrence")

	// The original transaction should still exist without recurrence
	updatedT, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{firstInstallment.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT.TransactionRecurrenceID, "original transaction should have no recurrence ID")
}

// TestInstallmentScenario3: transação com recorrência e sem split -> a parcela atual vira standalone; demais permanecem com recorrência (propagation=current)
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario3_WithRecurrenceNoSplitToNoRecurrencePropagationCurrent() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3, "should have 3 installments before update")

	installment2 := installmentsBefore[1]
	recurrenceID := lo.FromPtr(installment2.TransactionRecurrenceID)

	// Update installment 2 removing recurrence, propagation=current
	err = suite.Services.Transaction.Update(ctx, installment2.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings:  nil,
	})
	suite.Require().NoError(err)

	// installments 1 and 3 must remain in the original recurrence
	remaining, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(remaining, 2, "installments 1 and 3 should remain in the recurrence")
	suite.Assert().Equal(installmentsBefore[0].ID, remaining[0].ID, "installment 1 should remain")
	suite.Assert().Equal(installmentsBefore[2].ID, remaining[1].ID, "installment 3 should remain")

	// installment 2 must be standalone
	updatedT, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT.TransactionRecurrenceID, "installment 2 should have no recurrence ID")

	// total 3 transactions in DB
	all, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(all, 3, "all 3 transactions should still exist")
}

// TestInstallmentScenario4: com recorrência (3x) sem split -> remove recorrência (propagation=current_and_future, target=installment 2)
// installment 2 vira standalone, installment 3 é deletado, installment 1 permanece na recorrência original
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario4_WithRecurrenceNoSplitToNoRecurrencePropagationCurrentAndFuture() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	installment3 := installmentsBefore[2]
	recurrenceID := lo.FromPtr(installment2.TransactionRecurrenceID)

	// Update installment 2 removing recurrence, propagation=current_and_future
	err = suite.Services.Transaction.Update(ctx, installment2.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings:  nil,
	})
	suite.Require().NoError(err)

	// installment 1 must still be in the original recurrence
	remaining, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(remaining, 1, "only installment 1 should remain in the recurrence")
	suite.Assert().Equal(installment1.ID, remaining[0].ID)

	// installment 2 must be standalone
	updatedT2, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT2.TransactionRecurrenceID, "installment 2 should have no recurrence ID")

	// installment 3 must be deleted
	deletedResults, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: []int{installment3.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(deletedResults, 0, "installment 3 should be deleted")

	// total 2 transactions in DB
	all, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(all, 2)
}

// TestInstallmentScenario5: recorrência 3x mensal sem split -> aumenta para 5x (propagation=all)
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5_IncreaseInstallmentCountPropagationAll() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	firstInstallment := installmentsBefore[0]
	recurrenceID := lo.FromPtr(firstInstallment.TransactionRecurrenceID)

	// Update to 5 installments, propagation=all
	err = suite.Services.Transaction.Update(ctx, firstInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  5,
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 5, "should have 5 installments after update")

	// all must share the same recurrenceID
	for i, t := range installmentsAfter {
		suite.Assert().Equal(recurrenceID, lo.FromPtr(t.TransactionRecurrenceID), "installment %d should have recurrenceID", i+1)
		suite.Assert().Equal(i+1, lo.FromPtr(t.InstallmentNumber), "installment number should match index")
	}

	// check dates: installment N should be d + (N-1) months
	for i, t := range installmentsAfter {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be d + %d months", i+1, i)
	}

	// recurrence record should reflect 5 installments
	suite.Assert().Equal(5, installmentsAfter[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario5b: increase installments from 3→6 editing a MIDDLE installment (propagation=all).
// Regression: new installments must continue sequentially from the last existing date, not
// offset from the edited transaction's date.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5b_IncreaseInstallmentsFromMiddleInstallment() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC) // installment 1 = April

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	// Edit installment 3 (the LAST one, June) — increase total to 6
	lastInstallment := before[2]
	suite.Require().Equal(3, lo.FromPtr(lastInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, lastInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 3,
			TotalInstallments:  6,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 6, "should have 6 installments after update")

	// Dates must be sequential monthly: Apr, May, Jun, Jul, Aug, Sep
	for i, t := range after {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	suite.Assert().Equal(6, after[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario5c: increase installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installments must continue sequentially from the last existing date (installment 3),
// not offset from the edited transaction's date (installment 2).
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5c_IncreaseInstallmentsFromSecondInstallment() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC) // installment 1 = April

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	// Edit installment 2 (May) — increase total to 6
	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 6, "should have 6 installments after update")

	// Dates must be sequential monthly: Apr, May, Jun, Jul, Aug, Sep
	// New installments (4,5,6) anchor from last existing (installment 3 = Jun),
	// NOT from edited installment (2 = May)
	for i, t := range after {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	suite.Assert().Equal(6, after[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario5d: increase shared expense installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installment dates must anchor from last existing, not from the edited transaction.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5d_IncreaseInstallments_SharedExpense_FromSecondInstallment() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "shared expense",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	// Edit installment 2 (May) — increase total to 6
	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 6, "userA should have 6 installments")

	// Dates: Apr, May, Jun, Jul, Aug, Sep
	for i, t := range after {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	// userB should also have 6 linked transactions
	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 6, "userB should have 6 linked transactions")

	suite.Assert().Equal(6, after[0].TransactionRecurrence.Installments)
}

// TestPartnerCategorizeRecurringSplit_NoDuplication is a regression for the
// duplication bug: a partner categorizing (editing the category of) their mirror
// installment of a recurring split with propagation=current_and_future caused
// normalizeInstallments to create phantom duplicate installments on the
// partner's account. Each partner split installment carries its OWN recurrence
// (Installments=Total but a single backing row), so without the isLinkedTxEdit
// guard expectedCount (Total) dwarfs existingCount (1) and the missing
// installments are wrongly created.
func (suite *TransactionUpdateWithDBTestSuite) TestPartnerCategorizeRecurringSplit_NoDuplication() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	categoryB, err := suite.createTestCategory(ctx, userB)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      categoryA.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "shared recurring expense",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// userB starts with exactly 3 mirror installments.
	beforeB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(beforeB, 3, "userB should start with 3 mirror installments")

	// All of userB's installments must share ONE recurrence (regression for the
	// per-installment recurrence creation bug).
	suite.Require().NotNil(beforeB[0].TransactionRecurrenceID)
	for _, t := range beforeB {
		suite.Require().NotNil(t.TransactionRecurrenceID)
		suite.Assert().Equal(*beforeB[0].TransactionRecurrenceID, *t.TransactionRecurrenceID,
			"userB installments must share a single recurrence")
	}

	// userB (the partner) categorizes their first installment, propagating forward.
	err = suite.Services.Transaction.Update(ctx, beforeB[0].ID, userB.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		CategoryID:          lo.ToPtr(categoryB.ID),
	})
	suite.Require().NoError(err)

	// No phantom installments may be created on the partner's side.
	afterB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterB, 3, "userB must still have 3 installments — no duplication")

	// The author's side is untouched.
	afterA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterA, 3, "userA should still have 3 installments")
}

// TestInstallmentScenario5e: increase own income installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installment dates must anchor from last existing, not from the edited transaction.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5e_IncreaseInstallments_OwnIncome_FromSecondInstallment() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeIncome,
		Amount:          500,
		Date:            domain.Date{Time: d},
		Description:     "own income",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 6, "should have 6 installments")

	for i, t := range after {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	suite.Assert().Equal(6, after[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario5f: increase shared income installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installment dates must anchor from last existing, not from the edited transaction.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5f_IncreaseInstallments_SharedIncome_FromSecondInstallment() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeIncome,
		Amount:          500,
		Date:            domain.Date{Time: d},
		Description:     "shared income",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 6, "userA should have 6 installments")

	for i, t := range after {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 6, "userB should have 6 linked transactions")

	suite.Assert().Equal(6, after[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario5g: increase same-user transfer installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installment dates must anchor from last existing, not from the edited transaction.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5g_IncreaseInstallments_OwnTransfer_FromSecondInstallment() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account1, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	account2, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:            account1.ID,
		DestinationAccountID: lo.ToPtr(account2.ID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               200,
		Date:                 domain.Date{Time: d},
		Description:          "own transfer",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// Same-user transfer: 3 debit + 3 credit = 6 txs
	allBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Require().Len(allBefore, 6)

	// Get debit side (source account) sorted by installment
	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account1.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings:  domain.TransactionPropagationSettingsAll,
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(account2.ID),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
	})
	suite.Require().NoError(err)

	// Debit side: 6 installments with correct dates
	afterDebit, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account1.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterDebit, 6, "should have 6 debit installments")

	for i, t := range afterDebit {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "debit installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	// Credit side: also 6
	afterCredit, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &user.ID,
		AccountIDs: []int{account2.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterCredit, 6, "should have 6 credit installments")

	// Total: 12 txs (6 debit + 6 credit)
	allAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allAfter, 12)
}

// TestInstallmentScenario5h: increase cross-user transfer installments from 3→6 editing installment 2 (propagation=all).
// Regression: new installment dates must anchor from last existing, not from the edited transaction.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario5h_IncreaseInstallments_CrossUserTransfer_FromSecondInstallment() {
	ctx := context.Background()
	author, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	toUser, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	authorAccount, err := suite.createTestAccount(ctx, author)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, author.ID, toUser.ID, 100)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, author.ID, &domain.TransactionCreateRequest{
		AccountID:            authorAccount.ID,
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               200,
		Date:                 domain.Date{Time: d},
		Description:          "cross-user transfer",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// Author: 3 debit (private) + 3 fromTx (shared) = 6
	authorBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &author.ID})
	suite.Require().NoError(err)
	suite.Require().Len(authorBefore, 6)

	// toUser: 3 credit (shared)
	toUserBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &toUser.ID})
	suite.Require().NoError(err)
	suite.Require().Len(toUserBefore, 3)

	// Get author debit side sorted by installment
	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &author.ID,
		AccountIDs: []int{authorAccount.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 3)

	secondInstallment := before[1]
	suite.Require().Equal(2, lo.FromPtr(secondInstallment.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, secondInstallment.ID, author.ID, &domain.TransactionUpdateRequest{
		PropagationSettings:  domain.TransactionPropagationSettingsAll,
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  6,
		},
	})
	suite.Require().NoError(err)

	// Author debit side: 6 installments with correct dates
	afterDebit, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &author.ID,
		AccountIDs: []int{authorAccount.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterDebit, 6, "author should have 6 debit installments")

	for i, t := range afterDebit {
		expected := clampToEndOfMonth(d, d.Year(), d.Month()+time.Month(i))
		suite.Assert().Equal(expected, t.Date, "debit installment %d date should be %v, got %v", i+1, expected, t.Date)
	}

	// Author fromTx side: 6 credit on shared account
	afterFromTx, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &author.ID,
		AccountIDs: []int{conn.FromAccountID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterFromTx, 6, "author should have 6 fromTx installments")

	// toUser: 6 credit on shared account
	toUserAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &toUser.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserAfter, 6, "toUser should have 6 credit installments")

	// Total: author 12 + toUser 6 = 18
	suite.Assert().Equal(6, afterDebit[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario6: recorrência 5x mensal sem split -> diminui para 3x (propagation=all)
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario6_DecreaseInstallmentCountPropagationAll() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  5,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 5)

	firstInstallment := installmentsBefore[0]
	installment4 := installmentsBefore[3]
	installment5 := installmentsBefore[4]
	recurrenceID := lo.FromPtr(firstInstallment.TransactionRecurrenceID)

	// Update to 3 installments, propagation=all
	err = suite.Services.Transaction.Update(ctx, firstInstallment.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 3, "should have 3 installments after update")

	// installments 4 and 5 must be deleted
	deleted, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: []int{installment4.ID, installment5.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(deleted, 0, "installments 4 and 5 should be deleted")

	// recurrence record should reflect 3 installments
	suite.Assert().Equal(3, installmentsAfter[0].TransactionRecurrence.Installments)
}

// TestInstallmentScenario7: recorrência 5x mensal sem split -> diminui para 2x (propagation=current_and_future, target=installment 2)
// installment 1 permanece na recorrência original (shrinkada para 1x)
// installments 2 e 3 ficam numa nova recorrência de 2x
// installments 4 e 5 são deletados
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario7_DecreaseInstallmentCountPropagationCurrentAndFuture() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  5,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 5)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	installment4 := installmentsBefore[3]
	installment5 := installmentsBefore[4]
	oldRecurrenceID := lo.FromPtr(installment1.TransactionRecurrenceID)

	// Update installment 2 to 2 installments, propagation=current_and_future
	err = suite.Services.Transaction.Update(ctx, installment2.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  2,
		},
	})
	suite.Require().NoError(err)

	// installment 1 must remain in the original recurrence, shrunk to 1 installment
	oldRecurrenceInstallments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{oldRecurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(oldRecurrenceInstallments, 1, "only installment 1 should remain in the old recurrence")
	suite.Assert().Equal(installment1.ID, oldRecurrenceInstallments[0].ID)
	suite.Assert().Equal(1, oldRecurrenceInstallments[0].TransactionRecurrence.Installments, "old recurrence should be shrunk to 1")

	// installments 2 and 3 must be in a new recurrence with 2 installments
	updatedInstallment2, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().NotNil(updatedInstallment2.TransactionRecurrenceID)
	suite.Assert().NotEqual(oldRecurrenceID, lo.FromPtr(updatedInstallment2.TransactionRecurrenceID), "installment 2 should be in a new recurrence")

	newRecurrenceID := lo.FromPtr(updatedInstallment2.TransactionRecurrenceID)
	newBatch, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{newRecurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(newBatch, 2, "new recurrence should have 2 installments")
	suite.Assert().Equal(2, newBatch[0].TransactionRecurrence.Installments)

	// installments 4 and 5 must be deleted
	deleted, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: []int{installment4.ID, installment5.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(deleted, 0, "installments 4 and 5 should be deleted")

	// total 3 transactions in DB
	all, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(all, 3)
}

// TestInstallmentScenario8: recorrência 3x mensal sem split -> adiciona split (propagation=all)
// todos os 3 installments de userA ganham linked transactions de userB
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario8_AddSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	recurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)

	// Update installment 1 adding split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installmentsBefore[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// all 3 installments of userA must have a linked transaction for userB
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:        &userA.ID,
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 3)

	for i, t := range installmentsAfter {
		suite.Assert().Len(t.LinkedTransactions, 1, "installment %d should have 1 linked transaction", i+1)
		suite.Assert().Equal(userB.ID, t.LinkedTransactions[0].UserID, "linked transaction should belong to userB")
	}

	// userB must have 3 linked transactions, each with their own recurrenceID (separate from userA's)
	userBTransactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(userBTransactions, 3)

	userBRecurrenceID := lo.FromPtr(userBTransactions[0].TransactionRecurrenceID)
	suite.Assert().NotZero(userBRecurrenceID, "userB transactions should have a recurrenceID")
	suite.Assert().NotEqual(recurrenceID, userBRecurrenceID, "userB should have a separate recurrence from userA")

	for _, t := range userBTransactions {
		suite.Assert().Equal(userBRecurrenceID, lo.FromPtr(t.TransactionRecurrenceID), "all userB linked transactions should share the same recurrenceID")
	}
}

// TestInstallmentScenario9: recorrência 3x mensal com split -> remove split (propagation=all)
// todos os 3 linked de userB são deletados; installments de userA continuam com recorrência
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario9_RemoveSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	userBBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Require().Len(userBBefore, 3, "userB should have 3 linked transactions before update")

	recurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)

	// Update removing split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installmentsBefore[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{},
	})
	suite.Require().NoError(err)

	// userA's 3 installments must remain in the recurrence without linked transactions
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 3, "userA should still have 3 installments")

	for i, t := range installmentsAfter {
		suite.Assert().Len(t.LinkedTransactions, 0, "installment %d should have no linked transactions", i+1)
	}

	// all userB linked transactions must be deleted
	userBAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(userBAfter, 0, "userB transactions should all be deleted")
}

// TestInstallmentScenario10: recorrência 3x mensal sem split -> adiciona split (propagation=current, target=installment 2)
// só installment 2 de userA ganha linked transaction de userB; installments 1 e 3 permanecem sem split
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario10_AddSplitPropagationCurrent() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	installment3 := installmentsBefore[2]

	// Update installment 2 adding split, propagation=current
	err = suite.Services.Transaction.Update(ctx, installment2.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// installment 2 must have 1 linked transaction for userB
	updatedInstallment2, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(updatedInstallment2.LinkedTransactions, 1, "installment 2 should have 1 linked transaction")
	suite.Assert().Equal(userB.ID, updatedInstallment2.LinkedTransactions[0].UserID)

	// installments 1 and 3 must have no linked transactions
	for _, id := range []int{installment1.ID, installment3.ID} {
		t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{id}})
		suite.Require().NoError(err)
		suite.Assert().Len(t.LinkedTransactions, 0, "installment %d should have no linked transactions", id)
	}

	// total: 4 transactions (3 userA + 1 userB)
	allUserA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userA.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserA, 3)

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 1)
}

// TestInstallmentScenario11: recorrência 3x mensal sem split -> adiciona split (propagation=current_and_future, target=installment 2)
// installments 2 e 3 de userA ganham linked de userB; installment 1 permanece sem split
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario11_AddSplitPropagationCurrentAndFuture() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	oldRecurrenceID := lo.FromPtr(installment1.TransactionRecurrenceID)

	// Update installment 2 adding split, propagation=current_and_future
	// repetitions=2: the new batch covers installments 2 and 3
	err = suite.Services.Transaction.Update(ctx, installment2.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  2,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// installment 1 must remain in the old recurrence without split
	remaining, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{oldRecurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(remaining, 1)
	suite.Assert().Equal(installment1.ID, remaining[0].ID)
	suite.Assert().Len(remaining[0].LinkedTransactions, 0, "installment 1 should have no linked transactions")

	// installments 2 and 3 must be in the new recurrence with split
	updatedInstallment2, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	newRecurrenceID := lo.FromPtr(updatedInstallment2.TransactionRecurrenceID)
	suite.Assert().NotZero(newRecurrenceID)
	suite.Assert().NotEqual(oldRecurrenceID, newRecurrenceID)
	suite.Assert().Len(updatedInstallment2.LinkedTransactions, 1, "installment 2 should have 1 linked transaction")
	suite.Assert().Equal(userB.ID, updatedInstallment2.LinkedTransactions[0].UserID)

	newBatch, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{newRecurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(newBatch, 2, "new recurrence should have 2 installments")

	for i, t := range newBatch {
		suite.Assert().Len(t.LinkedTransactions, 1, "installment %d of new batch should have 1 linked transaction", i+1)
	}

	// total: 3 userA + 2 userB = 5 transactions
	allUserA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userA.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserA, 3)

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 2)
}

// TestInstallmentScenario12: recorrência 3x mensal sem split -> remove recorrência e adiciona split (propagation=all)
// installments 2 e 3 são deletados; installment 1 vira standalone com linked de userB
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario12_RemoveRecurrenceAddSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	installment3 := installmentsBefore[2]
	recurrenceID := lo.FromPtr(installment1.TransactionRecurrenceID)

	// Update installment 1: remove recurrence, add split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installment1.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:  nil,
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// installments 2 and 3 must be deleted
	deleted, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID, installment3.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(deleted, 0, "installments 2 and 3 should be deleted")

	// recurrence record must be deleted (no transactions reference it)
	noRecurrence, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(noRecurrence, 0)

	// installment 1 must be standalone with linked transaction for userB
	updatedT1, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment1.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT1.TransactionRecurrenceID, "installment 1 should be standalone")
	suite.Assert().Len(updatedT1.LinkedTransactions, 1, "installment 1 should have 1 linked transaction")
	suite.Assert().Equal(userB.ID, updatedT1.LinkedTransactions[0].UserID)

	// total: 2 transactions (1 userA + 1 userB)
	allUserA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userA.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserA, 1)

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 1)
}

// TestInstallmentScenario13: recorrência 3x mensal com split -> remove recorrência e remove split (propagation=all)
// todas as parcelas de userB são deletadas; installments 2 e 3 de userA são deletados; installment 1 vira standalone sem split
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario13_RemoveRecurrenceRemoveSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	recurrenceID := lo.FromPtr(installment1.TransactionRecurrenceID)

	userBBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Require().Len(userBBefore, 3)

	// Update installment 1: remove recurrence, remove split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installment1.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:  nil,
		SplitSettings:       []domain.SplitSettings{},
	})
	suite.Require().NoError(err)

	// recurrence must be fully deleted
	noRecurrence, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(noRecurrence, 0)

	// installment 1 must be standalone without split
	updatedT1, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment1.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT1.TransactionRecurrenceID)
	suite.Assert().Len(updatedT1.LinkedTransactions, 0)

	// total: 1 transaction only (fromTxs also deleted with split removal)
	allUserA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userA.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserA, 1)

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 0)
}

// TestInstallmentScenario14: recorrência 3x mensal com split -> remove recorrência e split (propagation=current, target=installment 2)
// installment 2 vira standalone sem split; linked de userB para installment 2 é deletado
// installments 1 e 3 (com linked de userB) permanecem na recorrência original
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario14_RemoveRecurrenceRemoveSplitPropagationCurrent() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	installment1 := installmentsBefore[0]
	installment2 := installmentsBefore[1]
	installment3 := installmentsBefore[2]
	recurrenceID := lo.FromPtr(installment1.TransactionRecurrenceID)

	// Update installment 2: remove recurrence + split, propagation=current
	err = suite.Services.Transaction.Update(ctx, installment2.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings:  nil,
		SplitSettings:       []domain.SplitSettings{},
	})
	suite.Require().NoError(err)

	// installments 1 and 3 must remain in the original recurrence with their linked transactions
	remaining, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(remaining, 2)
	suite.Assert().Equal(installment1.ID, remaining[0].ID)
	suite.Assert().Equal(installment3.ID, remaining[1].ID)

	for i, t := range remaining {
		suite.Assert().Len(t.LinkedTransactions, 1, "installment %d should still have its linked transaction (to)", i+1)
	}

	// installment 2 must be standalone without split
	updatedT2, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{installment2.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Nil(updatedT2.TransactionRecurrenceID)
	suite.Assert().Len(updatedT2.LinkedTransactions, 0)

	// total: userA has 3 main txs (installments 1,2,3 — no fromTxs for shared expenses)
	allUserA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userA.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserA, 3)

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 2)
}

// TestInstallmentScenario15: recorrência 3x mensal com split -> aumenta para 5x mantendo split (propagation=all)
// todos os 5 installments de userA têm linked de userB; total 10 transações
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario15_IncreaseInstallmentsKeepSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 3)

	recurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)

	// Update to 5 installments keeping split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installmentsBefore[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  5,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:        &userA.ID,
		AccountIDs:    []int{accountA.ID},
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 5, "userA should have 5 installments")

	// After update, all installments have only toTx (update removes fromTx due to splitHasChanged)
	for i, t := range installmentsAfter {
		suite.Assert().Len(t.LinkedTransactions, 1, "installment %d should have 1 linked transaction (to only)", i+1)
		suite.Assert().Equal(userB.ID, t.LinkedTransactions[0].UserID)
	}

	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 5, "userB should have 5 linked transactions")
}

// TestInstallmentScenario16: recorrência 5x mensal com split -> diminui para 3x e remove split (propagation=all)
// installments 4 e 5 de userA são deletados; todos os 5 linked de userB são deletados; 3 installments de userA permanecem sem split
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario16_DecreaseInstallmentsRemoveSplitPropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  5,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 5)

	installment4 := installmentsBefore[3]
	installment5 := installmentsBefore[4]
	recurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)

	// Update to 3 installments, remove split, propagation=all
	err = suite.Services.Transaction.Update(ctx, installmentsBefore[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{},
	})
	suite.Require().NoError(err)

	// 3 installments remain in the recurrence without split
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		RecurrenceIDs: []int{recurrenceID},
		SortBy:        &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 3)

	for i, t := range installmentsAfter {
		suite.Assert().Len(t.LinkedTransactions, 0, "installment %d should have no linked transactions", i+1)
	}

	// installments 4 and 5 must be deleted
	deleted, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		IDs: []int{installment4.ID, installment5.ID},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(deleted, 0)

	// all userB transactions must be deleted
	allUserB, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(allUserB, 0)

	suite.Assert().Equal(3, installmentsAfter[0].TransactionRecurrence.Installments)
}

func assertTransaction(suite *ServiceTestWithDBSuite, actual, expected *domain.Transaction) {
	suite.Assert().NotNil(actual, "transaction should not be nil")

	if expected.ID != 0 {
		suite.Assert().Equal(expected.ID, actual.ID, "expected.ID")
	}

	suite.Assert().Equal(expected.Amount, actual.Amount, "expected.Amount")
	suite.Assert().Equal(expected.Type, actual.Type, "expected.Type")
	suite.Assert().Equal(expected.OperationType, actual.OperationType, "expected.OperationType")
	suite.Assert().Equal(expected.AccountID, actual.AccountID, "expected.AccountID")
	if expected.CategoryID != nil {
		suite.Assert().Equal(*expected.CategoryID, lo.FromPtr(actual.CategoryID), "expected.CategoryID")
	} else {
		suite.Assert().Nil(actual.CategoryID, "expected.CategoryID")
	}
	suite.Assert().Equal(expected.Date, actual.Date, "expected.Date")
	suite.Assert().Equal(expected.Description, actual.Description, "expected.Description")
	suite.Assert().Equal(expected.UserID, actual.UserID, "expected.UserID")
	suite.Assert().Equal(lo.FromPtr(expected.OriginalUserID), lo.FromPtr(actual.OriginalUserID), "expected.OriginalUserID")

	if len(expected.Tags) != len(actual.Tags) {
		suite.T().Fatalf("len(expected.Tags) != len(actual.Tags): %d != %d", len(expected.Tags), len(actual.Tags))
	}
	for i := range expected.Tags {
		if expected.Tags[i].ID != 0 {
			suite.Assert().Equalf(expected.Tags[i].ID, actual.Tags[i].ID, "expected.Tags[%d].ID", i)
		}
		suite.Assert().Equalf(expected.Tags[i].Name, actual.Tags[i].Name, "expected.Tags[%d].Name", i)
	}

	if len(expected.LinkedTransactions) != len(actual.LinkedTransactions) {
		suite.T().Fatalf("len(expected.LinkedTransactions) != len(actual.LinkedTransactions): %d != %d", len(expected.LinkedTransactions), len(actual.LinkedTransactions))
	}
	for i := range expected.LinkedTransactions {
		if expected.LinkedTransactions[i].ID != 0 {
			suite.Assert().Equalf(expected.LinkedTransactions[i].ID, actual.LinkedTransactions[i].ID, "expected.LinkedTransactions[%d].ID", i)
		}
		suite.Assert().Equalf(expected.LinkedTransactions[i].Amount, actual.LinkedTransactions[i].Amount, "expected.LinkedTransactions[%d].Amount", i)
		suite.Assert().Equalf(expected.LinkedTransactions[i].Date, actual.LinkedTransactions[i].Date, "expected.LinkedTransactions[%d].Date", i)
		suite.Assert().Equalf(expected.LinkedTransactions[i].Description, actual.LinkedTransactions[i].Description, "expected.LinkedTransactions[%d].Description", i)
		suite.Assert().Equalf(expected.LinkedTransactions[i].Type, actual.LinkedTransactions[i].Type, "expected.LinkedTransactions[%d].Type", i)
		suite.Assert().Equalf(expected.LinkedTransactions[i].OperationType, actual.LinkedTransactions[i].OperationType, "expected.LinkedTransactions[%d].OperationType", i)
		suite.Assert().Equalf(lo.FromPtr(expected.LinkedTransactions[i].CategoryID), lo.FromPtr(actual.LinkedTransactions[i].CategoryID), "expected.LinkedTransactions[%d].CategoryID", i)
		suite.Assert().Equalf(expected.LinkedTransactions[i].UserID, actual.LinkedTransactions[i].UserID, "expected.LinkedTransactions[%d].UserID", i)
		suite.Assert().Equalf(lo.FromPtr(expected.LinkedTransactions[i].OriginalUserID), lo.FromPtr(actual.LinkedTransactions[i].OriginalUserID), "expected.LinkedTransactions[%d].OriginalUserID", i)
		suite.Assert().Equalf(len(expected.LinkedTransactions[i].Tags), len(actual.LinkedTransactions[i].Tags), "len(expected.LinkedTransactions[%d].Tags)", i)
		for j := range expected.LinkedTransactions[i].Tags {
			if expected.LinkedTransactions[i].Tags[j].ID != 0 {
				suite.Assert().Equalf(expected.LinkedTransactions[i].Tags[j].ID, actual.LinkedTransactions[i].Tags[j].ID, "expected.LinkedTransactions[%d].Tags[%d].ID", i, j)
			}
			suite.Assert().Equalf(expected.LinkedTransactions[i].Tags[j].Name, actual.LinkedTransactions[i].Tags[j].Name, "expected.LinkedTransactions[%d].Tags[%d].Name", i, j)
		}
	}
}

// ─── Settlement sync tests ───────────────────────────────────────────────────

func (suite *TransactionUpdateWithDBTestSuite) settlementsForSource(ctx context.Context, sourceTransactionID int) []*domain.Settlement {
	suite.T().Helper()
	settlements, err := suite.Repos.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{sourceTransactionID},
	})
	suite.Require().NoError(err)
	return settlements
}

// 2.1 Amount change: adding a split with explicit amount syncs that amount into the settlement
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_AmountChange() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	// Create without split
	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          200,
		Date:            domain.Date{Time: d},
		Description:     "test",
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)
	suite.Assert().Empty(suite.settlementsForSource(ctx, t.ID))

	// Add split with explicit amount=80
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Amount: lo.ToPtr(int64(80))}},
	}))

	settlements := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(settlements, 1)
	suite.Assert().Equal(int64(80), settlements[0].Amount)
	suite.Assert().Equal(domain.SettlementTypeCredit, settlements[0].Type)
	suite.Assert().Equal(conn.FromAccountID, settlements[0].AccountID)
	suite.Assert().Equal(userA.ID, settlements[0].UserID)
}

// 2.2 Type change expense→income flips credit→debit
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_TypeExpenseToIncome() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)

	// verify initial credit settlement
	before := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(before, 1)
	suite.Assert().Equal(domain.SettlementTypeCredit, before[0].Type)

	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	after := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(after, 1)
	suite.Assert().Equal(domain.SettlementTypeDebit, after[0].Type)
}

// 2.3 Type change income→expense flips debit→credit (round-trip via expense→income→expense)
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_TypeIncomeToExpense() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	// Create expense with split → credit settlement
	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)

	// Update: expense→income → debit settlement
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))
	mid := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(mid, 1)
	suite.Assert().Equal(domain.SettlementTypeDebit, mid[0].Type)

	// Update: income→expense → credit settlement
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		TransactionType: lo.ToPtr(domain.TransactionTypeExpense),
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	after := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(after, 1)
	suite.Assert().Equal(domain.SettlementTypeCredit, after[0].Type)
}

// 2.4 Added split (no split → with split) creates settlement
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_AddSplit() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)
	suite.Assert().Empty(suite.settlementsForSource(ctx, t.ID))

	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	after := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(after, 1)
	suite.Assert().Equal(domain.SettlementTypeCredit, after[0].Type)
	suite.Assert().Equal(int64(50), after[0].Amount)
}

// 2.5 Removed split (with split → no split) deletes settlement via cascade
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_RemoveSplit() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)
	suite.Require().Len(suite.settlementsForSource(ctx, t.ID), 1)

	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		// no SplitSettings → removes split
	}))

	suite.Assert().Empty(suite.settlementsForSource(ctx, t.ID))
}

// 2.6 Account change updates settlement account_id
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_AccountChange() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	accountA2, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	t, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{UserID: &userA.ID, AccountIDs: []int{accountA.ID}})
	suite.Require().NoError(err)

	before := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(before, 1)
	// Find the settlement for the toTx (accountID = conn.FromAccountID)
	var beforeToSettlement *domain.Settlement
	for _, s := range before {
		if s.AccountID == conn.FromAccountID {
			beforeToSettlement = s
		}
	}
	suite.Require().NotNil(beforeToSettlement)

	suite.Require().NoError(suite.Services.Transaction.Update(ctx, t.ID, userA.ID, &domain.TransactionUpdateRequest{
		AccountID:     lo.ToPtr(accountA2.ID),
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	after := suite.settlementsForSource(ctx, t.ID)
	suite.Require().Len(after, 1, "UPDATE creates only 1 settlement (toTx, skips same-user fromTx)")
	// settlement account is always conn.FromAccountID regardless of the author's personal account
	suite.Assert().Equal(conn.FromAccountID, after[0].AccountID)
}

// 2.7 Propagation=current only updates current installment's settlement
// Uses type change (expense→income flips credit→debit) since type changes apply without SplitHasChanged.
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_PropagationCurrent() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	installments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installments, 3)

	// Change only installment 2 type expense→income (propagation=current)
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, installments[1].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		TransactionType:     lo.ToPtr(domain.TransactionTypeIncome),
		SplitSettings:       []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	// installment 1: unchanged → 1 credit settlement (from CREATE, toTx only)
	s1 := suite.settlementsForSource(ctx, installments[0].ID)
	suite.Require().Len(s1, 1)
	for _, s := range s1 {
		suite.Assert().Equal(domain.SettlementTypeCredit, s.Type)
	}

	// installment 2: flipped → 1 debit settlement (UPDATE creates only toTx settlement)
	s2 := suite.settlementsForSource(ctx, installments[1].ID)
	suite.Require().Len(s2, 1)
	suite.Assert().Equal(domain.SettlementTypeDebit, s2[0].Type)

	// installment 3: unchanged → 1 credit settlement (from CREATE, toTx only)
	s3 := suite.settlementsForSource(ctx, installments[2].ID)
	suite.Require().Len(s3, 1, "installment 3 unchanged, keeps 1 settlement from CREATE (toTx only)")
	for _, s := range s3 {
		suite.Assert().Equal(domain.SettlementTypeCredit, s.Type)
	}
}

// 2.8 Propagation=current_and_future updates current+future installments' settlements
// Uses type change (expense→income flips credit→debit) since type changes apply without SplitHasChanged.
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_PropagationCurrentAndFuture() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	installments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installments, 3)

	// Change installment 2+ type expense→income (propagation=current_and_future)
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, installments[1].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		TransactionType:     lo.ToPtr(domain.TransactionTypeIncome),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  2,
		},
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	// installment 1 (past): unchanged → 1 credit settlement (from CREATE, toTx only)
	s1 := suite.settlementsForSource(ctx, installments[0].ID)
	suite.Require().Len(s1, 1)
	for _, s := range s1 {
		suite.Assert().Equal(domain.SettlementTypeCredit, s.Type)
	}

	// installments 2 and 3 (current+future): flipped → debit
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	updatedInstallments := make([]*domain.Transaction, 0)
	for _, t := range installmentsAfter {
		if t.ID != installments[0].ID {
			updatedInstallments = append(updatedInstallments, t)
		}
	}
	suite.Require().Len(updatedInstallments, 2)
	for _, t := range updatedInstallments {
		s := suite.settlementsForSource(ctx, t.ID)
		suite.Require().Len(s, 1, "installment %d should have 1 settlement", t.ID)
		suite.Assert().Equal(domain.SettlementTypeDebit, s[0].Type, "installment %d settlement should be debit", t.ID)
	}
}

// 2.9 Propagation=all updates all installments' settlements
// Uses type change (expense→income flips all 3 settlements from credit→debit).
func (suite *TransactionUpdateWithDBTestSuite) TestSettlementSync_PropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	installments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installments, 3)

	// All 3 should start as credit (CREATE creates 1 settlement per installment, toTx only)
	for _, t := range installments {
		s := suite.settlementsForSource(ctx, t.ID)
		suite.Require().Len(s, 1, "CREATE creates 1 settlement per installment (toTx only)")
		for _, settlement := range s {
			suite.Assert().Equal(domain.SettlementTypeCredit, settlement.Type)
		}
	}

	// Change type to income for all installments (propagation=all)
	suite.Require().NoError(suite.Services.Transaction.Update(ctx, installments[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		TransactionType:     lo.ToPtr(domain.TransactionTypeIncome),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	}))

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsAfter, 3)

	for _, t := range installmentsAfter {
		s := suite.settlementsForSource(ctx, t.ID)
		suite.Require().Len(s, 1, "installment %d should have 1 settlement", t.ID)
		suite.Assert().Equal(domain.SettlementTypeDebit, s[0].Type, "installment %d settlement should be debit after type change to income", t.ID)
	}
}

// ─── Issue #117: linked-transaction edits must not create stray settlements ──────
//
// Background: when the non-original side of a shared expense edits their linked
// transaction, only `amount` should touch settlements. Edits restricted to
// `date`, `description`, or `category_id` must leave every settlement untouched
// — the partner's tx is not a valid `SourceTransactionID` for settlement keys.
//
// Helpers below set up a 100/50/50 shared expense between userA and userB and
// snapshot the original settlement so each test can assert byte-identical state
// (or, for the amount case, a controlled delete+recreate on the source).

type linkedTxFixture struct {
	userA          *domain.User
	userB          *domain.User
	conn           *domain.UserConnection
	authorTx       *domain.Transaction // userA's source tx
	linkedTx       *domain.Transaction // userB's linked tx
	categoryA2     *domain.Category    // alternate category for userA
	categoryB1     *domain.Category    // userB's local category (linked tx has CategoryID=nil at creation)
	settlementsAt0 []*domain.Settlement
}

func (suite *TransactionUpdateWithDBTestSuite) setupSharedExpenseForLinkedTxEditTests(ctx context.Context, amount int64) *linkedTxFixture {
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	categoryA2, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	categoryB, err := suite.createTestCategory(ctx, userB)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      categoryA.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          amount,
		Date:            domain.Date{Time: d},
		Description:     "shared expense",
		SplitSettings:   []domain.SplitSettings{{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	authorTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
	})
	suite.Require().NoError(err)

	linkedTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
	})
	suite.Require().NoError(err)

	settlements := suite.settlementsForSource(ctx, authorTx.ID)
	suite.Require().Len(settlements, 1, "shared expense must seed one settlement on creation")

	return &linkedTxFixture{
		userA:          userA,
		userB:          userB,
		conn:           conn,
		authorTx:       authorTx,
		linkedTx:       linkedTx,
		categoryA2:     categoryA2,
		categoryB1:     categoryB,
		settlementsAt0: settlements,
	}
}

// assertSettlementsUnchanged confirms settlements for the source transaction are
// byte-identical (same IDs, amounts, account_id, type) — i.e. NOT touched by the
// update path (no delete+recreate).
func (suite *TransactionUpdateWithDBTestSuite) assertSettlementsUnchanged(ctx context.Context, sourceTxID int, expected []*domain.Settlement) {
	suite.T().Helper()
	actual := suite.settlementsForSource(ctx, sourceTxID)
	suite.Require().Lenf(actual, len(expected), "settlement count must not change for source=%d", sourceTxID)
	for i := range expected {
		suite.Assert().Equalf(expected[i].ID, actual[i].ID, "settlement[%d].ID must be preserved (no delete+recreate)", i)
		suite.Assert().Equalf(expected[i].Amount, actual[i].Amount, "settlement[%d].Amount", i)
		suite.Assert().Equalf(expected[i].AccountID, actual[i].AccountID, "settlement[%d].AccountID", i)
		suite.Assert().Equalf(expected[i].Type, actual[i].Type, "settlement[%d].Type", i)
		suite.Assert().Equalf(expected[i].UserID, actual[i].UserID, "settlement[%d].UserID", i)
		suite.Assert().Equalf(expected[i].SourceTransactionID, actual[i].SourceTransactionID, "settlement[%d].SourceTransactionID", i)
	}
}

// (a) UserB (non-original) edits ONLY the category on their linked tx →
// settlements must remain untouched. This is the exact reproduction from #117.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue117_LinkedTxCategoryEditDoesNotTouchSettlements() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	err := suite.Services.Transaction.Update(ctx, fx.linkedTx.ID, fx.userB.ID, &domain.TransactionUpdateRequest{
		CategoryID: lo.ToPtr(fx.categoryB1.ID),
	})
	suite.Require().NoError(err)

	suite.assertSettlementsUnchanged(ctx, fx.authorTx.ID, fx.settlementsAt0)
	// And the linked tx itself must not have spawned a stray settlement keyed off its own ID.
	stray := suite.settlementsForSource(ctx, fx.linkedTx.ID)
	suite.Assert().Empty(stray, "linked tx must never appear as SourceTransactionID — that key belongs to the author's tx")
}

// (b) UserB edits only description → no settlement change.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue117_LinkedTxDescriptionEditDoesNotTouchSettlements() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	err := suite.Services.Transaction.Update(ctx, fx.linkedTx.ID, fx.userB.ID, &domain.TransactionUpdateRequest{
		Description: lo.ToPtr("user B's local description"),
	})
	suite.Require().NoError(err)

	suite.assertSettlementsUnchanged(ctx, fx.authorTx.ID, fx.settlementsAt0)
	suite.Assert().Empty(suite.settlementsForSource(ctx, fx.linkedTx.ID))
}

// (c) UserB edits only date → no settlement change.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue117_LinkedTxDateEditDoesNotTouchSettlements() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	newDate := domain.Date{Time: fx.linkedTx.Date.AddDate(0, 0, 5)}
	err := suite.Services.Transaction.Update(ctx, fx.linkedTx.ID, fx.userB.ID, &domain.TransactionUpdateRequest{
		Date: &newDate,
	})
	suite.Require().NoError(err)

	suite.assertSettlementsUnchanged(ctx, fx.authorTx.ID, fx.settlementsAt0)
	suite.Assert().Empty(suite.settlementsForSource(ctx, fx.linkedTx.ID))
}

// (d) UserB edits `amount` → only the partner's own row mutates. The author's
// source transaction is NOT overwritten (a unilateral edit by the partner must
// not silently rewrite the author's value). Settlements derived from the source
// still reflect the partner's new amount.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue117_LinkedTxAmountEditRecomputesSettlementOnSource() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	const newAmount int64 = 60000
	originalSourceAmount := fx.authorTx.Amount

	err := suite.Services.Transaction.Update(ctx, fx.linkedTx.ID, fx.userB.ID, &domain.TransactionUpdateRequest{
		Amount: lo.ToPtr(newAmount),
	})
	suite.Require().NoError(err)

	// The author's source transaction must keep the value the author originally chose.
	authorAfter, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{fx.authorTx.ID}})
	suite.Require().NoError(err)
	suite.Assert().Equal(originalSourceAmount, authorAfter.Amount, "partner's amount edit must NOT rewrite the author's source amount")

	// The partner's own linked tx adopts the new amount.
	linkedAfter, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{fx.linkedTx.ID}})
	suite.Require().NoError(err)
	suite.Assert().Equal(newAmount, linkedAfter.Amount, "partner's own linked tx must reflect the new amount")

	// Settlement count on the source stays the same (1), and its amount mirrors
	// the partner's new linked tx amount; account/type/user semantics preserved.
	after := suite.settlementsForSource(ctx, fx.authorTx.ID)
	suite.Require().Len(after, 1, "amount edit must keep exactly one settlement on the source")
	suite.Assert().Equal(newAmount, after[0].Amount, "settlement amount must follow the partner's new linked tx amount")
	suite.Assert().Equal(fx.settlementsAt0[0].AccountID, after[0].AccountID, "settlement account must be the author's connection account")
	suite.Assert().Equal(fx.settlementsAt0[0].Type, after[0].Type, "settlement type must remain credit for an expense")
	suite.Assert().Equal(fx.userA.ID, after[0].UserID, "settlement must remain owned by the original author")

	// And no stray settlement was keyed off the linked tx ID.
	suite.Assert().Empty(suite.settlementsForSource(ctx, fx.linkedTx.ID))
}

// (e) UserA (original) edits ONLY the category on their own tx (resending the
// existing split settings so the API doesn't interpret it as "remove split") →
// settlements must remain untouched. Same rule, applied to the author side.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue117_OwnerCategoryEditDoesNotTouchSettlements() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	err := suite.Services.Transaction.Update(ctx, fx.authorTx.ID, fx.userA.ID, &domain.TransactionUpdateRequest{
		CategoryID:    lo.ToPtr(fx.categoryA2.ID),
		SplitSettings: []domain.SplitSettings{{ConnectionID: fx.conn.ID, Percentage: lo.ToPtr(50)}},
	})
	suite.Require().NoError(err)

	suite.assertSettlementsUnchanged(ctx, fx.authorTx.ID, fx.settlementsAt0)
}

// TestOffsetInstallments_PropagationAll_PreservesNumbers: update a recurrence created with
// current_installment=4, total=12 using propagation=all — installment numbers must stay 4-12.
func (suite *TransactionUpdateWithDBTestSuite) TestOffsetInstallments_PropagationAll_PreservesNumbers() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          150000,
		Date:            domain.Date{Time: d},
		Description:     "Offset installment test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 9, "should create 9 installments (4 through 12)")
	suite.Assert().Equal(4, lo.FromPtr(before[0].InstallmentNumber))
	suite.Assert().Equal(12, lo.FromPtr(before[8].InstallmentNumber))

	// Update description with propagation=all — should NOT change installment numbers or count
	err = suite.Services.Transaction.Update(ctx, before[0].ID, user.ID, &domain.TransactionUpdateRequest{
		Description:         lo.ToPtr("Updated description"),
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 9, "should still have 9 installments after update")

	for i, t := range after {
		expectedNum := 4 + i
		suite.Assert().Equal(expectedNum, lo.FromPtr(t.InstallmentNumber), "installment[%d] should be %d", i, expectedNum)
		suite.Assert().Equal("Updated description", t.Description, "installment[%d] description", i)
	}

	// Recurrence record should still have Installments=12
	recurrences, err := suite.Repos.TransactionRecurrence.Search(ctx, domain.TransactionRecurrenceFilter{
		IDs: []int{*after[0].TransactionRecurrenceID},
	})
	suite.Require().NoError(err)
	suite.Assert().Equal(12, recurrences[0].Installments)
}

// TestOffsetInstallments_PropagationAll_IncreaseTotalInstallments: increase total from 12 to 15
// on a recurrence with current_installment=4 — should add 3 new installments (13, 14, 15).
func (suite *TransactionUpdateWithDBTestSuite) TestOffsetInstallments_PropagationAll_IncreaseTotalInstallments() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Increase total test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 9)

	err = suite.Services.Transaction.Update(ctx, before[0].ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  15,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 12, "should have 12 installments (4 through 15)")
	suite.Assert().Equal(4, lo.FromPtr(after[0].InstallmentNumber))
	suite.Assert().Equal(15, lo.FromPtr(after[11].InstallmentNumber))

	for i, t := range after {
		suite.Assert().Equal(4+i, lo.FromPtr(t.InstallmentNumber), "installment[%d]", i)
	}
}

// TestOffsetInstallments_PropagationAll_DecreaseTotalInstallments: decrease total from 12 to 8
// on a recurrence with current_installment=4 — should keep 5 installments (4-8), remove 9-12.
func (suite *TransactionUpdateWithDBTestSuite) TestOffsetInstallments_PropagationAll_DecreaseTotalInstallments() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Decrease total test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
	})
	suite.Require().NoError(err)

	before, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(before, 9)

	err = suite.Services.Transaction.Update(ctx, before[0].ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  8,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 5, "should have 5 installments (4 through 8)")
	suite.Assert().Equal(4, lo.FromPtr(after[0].InstallmentNumber))
	suite.Assert().Equal(8, lo.FromPtr(after[4].InstallmentNumber))
}

// TestOffsetInstallments_StandaloneToRecurrenceWithOffset: standalone transaction converted to
// recurrence with current_installment=4, total=12 — should create 9 installments numbered 4-12.
func (suite *TransactionUpdateWithDBTestSuite) TestOffsetInstallments_StandaloneToRecurrenceWithOffset() {
	ctx := context.Background()
	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	account, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, user)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:       account.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Standalone to recurrence test",
	})
	suite.Require().NoError(err)

	standalone, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID: &user.ID,
	})
	suite.Require().NoError(err)
	suite.Require().Nil(standalone.TransactionRecurrenceID)

	err = suite.Services.Transaction.Update(ctx, standalone.ID, user.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &user.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(after, 9, "should have 9 installments (4 through 12)")

	for i, t := range after {
		suite.Assert().Equal(4+i, lo.FromPtr(t.InstallmentNumber), "installment[%d] should be %d", i, 4+i)
	}

	suite.Assert().Equal(standalone.ID, after[0].ID, "first installment should be the original transaction")
}

// TestOffsetInstallments_WithSplit_PropagationAll: update a split expense with offset installments
// — both user's and partner's installment numbers should be preserved.
func (suite *TransactionUpdateWithDBTestSuite) TestOffsetInstallments_WithSplit_PropagationAll() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          150000,
		Date:            domain.Date{Time: d},
		Description:     "Split offset test",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Amount: lo.ToPtr(int64(60000))},
		},
	})
	suite.Require().NoError(err)

	beforeA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(beforeA, 9, "userA should have 9 installments")

	// Update description with propagation=all
	err = suite.Services.Transaction.Update(ctx, beforeA[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		Description:         lo.ToPtr("Updated split offset"),
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 4,
			TotalInstallments:  12,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Amount: lo.ToPtr(int64(60000))},
		},
	})
	suite.Require().NoError(err)

	afterA, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(afterA, 9, "userA should still have 9 installments")

	for i, t := range afterA {
		suite.Assert().Equal(4+i, lo.FromPtr(t.InstallmentNumber), "userA installment[%d]", i)
		suite.Assert().Len(t.LinkedTransactions, 1, "userA installment[%d] should have 1 linked tx (to only)", i)
	}
}

// TestLinkedTransactionValidation_RejectsDisallowedFields verifies that updating a linked
// (partner-side) transaction with disallowed fields returns ErrLinkedTransactionDisallowedFieldChanged.
// Covers VAL-01.
func (suite *TransactionUpdateWithDBTestSuite) TestLinkedTransactionValidation_RejectsDisallowedFields() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	createReq := &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: time.Now()},
		Description:     "shared expense for disallowed fields test",
		Amount:          10000,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, createReq)
	suite.Require().NoError(err)

	// Fetch the created transaction to get the linked transaction ID
	parentTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
	})
	suite.Require().NoError(err)
	suite.Require().Len(parentTx.LinkedTransactions, 1, "parent transaction should have one linked transaction (to)")

	// Find the toTransaction (userB's linked tx)
	var linkedTxID int
	for _, lt := range parentTx.LinkedTransactions {
		if lt.UserID == userB.ID {
			linkedTxID = lt.ID
			break
		}
	}
	suite.Require().NotZero(linkedTxID, "should find userB's linked tx")

	assertDisallowedFieldError := func(desc string, updateReq *domain.TransactionUpdateRequest) {
		suite.Run(desc, func() {
			err := suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, updateReq)
			suite.Require().Error(err)
			var serviceErrs pkgErrors.ServiceErrors
			suite.Require().True(errors.As(err, &serviceErrs), "error should be ServiceErrors type")
			suite.Require().True(lo.SomeBy(serviceErrs, func(e *pkgErrors.ServiceError) bool {
				return lo.Contains(e.Tags, string(pkgErrors.ErrorTagLinkedTransactionDisallowedFieldChanged))
			}), "expected ErrorTagLinkedTransactionDisallowedFieldChanged in error tags")
		})
	}

	// Amount is now ALLOWED for linked transaction edits (validation was changed to permit it)
	newAmount := int64(20000)
	suite.Run("amount", func() {
		err := suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, &domain.TransactionUpdateRequest{
			Amount:              &newAmount,
			PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		})
		suite.Assert().NoError(err, "amount should be allowed for linked transaction edits")
	})

	assertDisallowedFieldError("account_id", &domain.TransactionUpdateRequest{
		AccountID:           lo.ToPtr(accountA.ID),
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	})

	assertDisallowedFieldError("transaction_type", &domain.TransactionUpdateRequest{
		TransactionType:     lo.ToPtr(domain.TransactionTypeIncome),
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	})

	assertDisallowedFieldError("recurrence_settings", &domain.TransactionUpdateRequest{
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	})

	assertDisallowedFieldError("split_settings", &domain.TransactionUpdateRequest{
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	})

	assertDisallowedFieldError("destination_account_id", &domain.TransactionUpdateRequest{
		DestinationAccountID: lo.ToPtr(accountA.ID),
		PropagationSettings:  domain.TransactionPropagationSettingsCurrent,
	})
}

// TestLinkedTransactionValidation_AllowsPermittedFields verifies that updating a linked
// (partner-side) transaction with allowed fields (date, description, category) succeeds.
// Covers VAL-02.
func (suite *TransactionUpdateWithDBTestSuite) TestLinkedTransactionValidation_AllowsPermittedFields() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	createReq := &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: time.Now()},
		Description:     "shared expense for allowed fields test",
		Amount:          10000,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, createReq)
	suite.Require().NoError(err)

	parentTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
	})
	suite.Require().NoError(err)
	suite.Require().Len(parentTx.LinkedTransactions, 1)

	// Find the toTransaction (userB's linked tx)
	var linkedTxID int
	for _, lt := range parentTx.LinkedTransactions {
		if lt.UserID == userB.ID {
			linkedTxID = lt.ID
			break
		}
	}
	suite.Require().NotZero(linkedTxID, "should find userB's linked tx")

	categoryB, err := suite.createTestCategory(ctx, userB)
	suite.Require().NoError(err)

	newDate := time.Now().AddDate(0, 0, 5)
	newDesc := "updated by userB"

	updateReq := &domain.TransactionUpdateRequest{
		Date:                &domain.Date{Time: newDate},
		Description:         &newDesc,
		CategoryID:          &categoryB.ID,
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	}

	err = suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, updateReq)
	suite.Require().NoError(err)

	updatedTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{linkedTxID},
	})
	suite.Require().NoError(err)
	suite.Equal(newDesc, updatedTx.Description, "description should have been updated")
	suite.Equal(&categoryB.ID, updatedTx.CategoryID, "category should have been updated")
}

// TestLinkedTransactionValidation_AllowsTagsOnly verifies that updating a linked transaction
// with only tags succeeds. Covers VAL-02.
func (suite *TransactionUpdateWithDBTestSuite) TestLinkedTransactionValidation_AllowsTagsOnly() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	createReq := &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: time.Now()},
		Description:     "shared expense for tags test",
		Amount:          10000,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, createReq)
	suite.Require().NoError(err)

	parentTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
	})
	suite.Require().NoError(err)
	suite.Require().Len(parentTx.LinkedTransactions, 1)

	// Find the toTransaction (userB's linked tx)
	var linkedTxID int
	for _, lt := range parentTx.LinkedTransactions {
		if lt.UserID == userB.ID {
			linkedTxID = lt.ID
			break
		}
	}
	suite.Require().NotZero(linkedTxID, "should find userB's linked tx")

	updateReq := &domain.TransactionUpdateRequest{
		Tags:                []domain.Tag{{Name: "linked-test-tag"}},
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
	}

	err = suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, updateReq)
	suite.Require().NoError(err)
}

// TestLinkedTransactionPropagation_DateDoesNotCrossToPartner verifies that when userB edits
// the date of a linked transaction with propagation=all, userA's installments are NOT shifted.
// Covers PROP-01.
func (suite *TransactionUpdateWithDBTestSuite) TestLinkedTransactionPropagation_DateDoesNotCrossToPartner() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	originalDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	createReq := &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: originalDate},
		Description:     "recurring shared expense",
		Amount:          10000,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, createReq)
	suite.Require().NoError(err)

	// Get userA's first installment (which has the linked transaction for userB)
	userATransactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userATransactions, 3, "userA should have 3 installments")

	firstInstallment := userATransactions[0]
	suite.Require().Len(firstInstallment.LinkedTransactions, 1, "first installment should have 1 linked tx (to)")

	// Find the toTransaction (userB's linked tx)
	var linkedTxID int
	for _, lt := range firstInstallment.LinkedTransactions {
		if lt.UserID == userB.ID {
			linkedTxID = lt.ID
			break
		}
	}
	suite.Require().NotZero(linkedTxID, "should find userB's linked tx")
	originalUserADate := firstInstallment.Date

	// userB shifts the linked transaction's date forward by 5 days, propagation=all
	newDate := time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)
	updateReq := &domain.TransactionUpdateRequest{
		Date:                &domain.Date{Time: newDate},
		PropagationSettings: domain.TransactionPropagationSettingsAll,
	}

	err = suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, updateReq)
	suite.Require().NoError(err)

	// Verify userA's installments are UNCHANGED
	userAAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userAAfter, 3, "userA should still have 3 installments")

	suite.Equal(
		originalUserADate.Day(),
		userAAfter[0].Date.Day(),
		"userA's first installment date should NOT have shifted after userB's edit",
	)
}

// TestLinkedTransactionPropagation_DescriptionDoesNotCrossToPartner verifies that when userB
// edits the description of a linked transaction with propagation=all, userA's transactions
// retain their original description.
// Covers PROP-01.
func (suite *TransactionUpdateWithDBTestSuite) TestLinkedTransactionPropagation_DescriptionDoesNotCrossToPartner() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	originalDate := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	originalDescription := "recurring shared expense description test"

	createReq := &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: originalDate},
		Description:     originalDescription,
		Amount:          10000,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	}

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, createReq)
	suite.Require().NoError(err)

	// Get userA's first installment to find the linked transaction
	userATransactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userATransactions, 3, "userA should have 3 installments")

	firstInstallment := userATransactions[0]
	suite.Require().Len(firstInstallment.LinkedTransactions, 1)

	// Find the toTransaction (userB's linked tx)
	var linkedTxID int
	for _, lt := range firstInstallment.LinkedTransactions {
		if lt.UserID == userB.ID {
			linkedTxID = lt.ID
			break
		}
	}
	suite.Require().NotZero(linkedTxID, "should find userB's linked tx")

	// userB changes the description with propagation=all
	newDesc := "userB changed this description"
	updateReq := &domain.TransactionUpdateRequest{
		Description:         &newDesc,
		PropagationSettings: domain.TransactionPropagationSettingsAll,
	}

	err = suite.Services.Transaction.Update(ctx, linkedTxID, userB.ID, updateReq)
	suite.Require().NoError(err)

	// Verify userA's transactions retain the original description
	userAAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userAAfter, 3, "userA should still have 3 installments")

	for i, tx := range userAAfter {
		suite.Equal(
			originalDescription,
			tx.Description,
			"userA installment[%d] description should NOT have changed after userB's edit", i,
		)
	}

	// Verify userB's linked transaction now has the new description
	userBTransactions, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().NotEmpty(userBTransactions)
	suite.Equal(newDesc, userBTransactions[0].Description, "userB's linked transaction description should be updated")
}

// TestIssue205_LinkedTxCosmeticEditFiresNoNotification verifies the partner can
// edit cosmetic fields (date/description) on their linked tx without notifying
// the author — the split_updated notification only fires when the amount changes.
// The request still carries the (unchanged) amount, as the frontend always sends it.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue205_LinkedTxCosmeticEditFiresNoNotification() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	svc := suite.Services.Transaction.(*transactionService)

	// Amount present but unchanged (== linked tx's current amount) + a description edit.
	data := &transactionUpdateData{
		userID:              fx.userB.ID,
		previousTransaction: *fx.linkedTx,
		isLinkedTxEdit:      true,
		scenario:            updateChanges{Value: NOT_CHANGED},
		req: &domain.TransactionUpdateRequest{
			Amount:      lo.ToPtr(fx.linkedTx.Amount),
			Description: lo.ToPtr("userB local note"),
		},
	}

	events := svc.collectSplitUpdatedEvents(ctx, fx.userB.ID, []int{fx.authorTx.ID}, data)
	suite.Assert().Empty(events, "cosmetic linked-tx edit (amount unchanged) must not notify the author")
}

// TestIssue205_LinkedTxAmountEditFiresNotification verifies the author IS notified
// when the partner actually changes the amount on their linked tx.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue205_LinkedTxAmountEditFiresNotification() {
	ctx := context.Background()
	fx := suite.setupSharedExpenseForLinkedTxEditTests(ctx, 30000)

	svc := suite.Services.Transaction.(*transactionService)

	data := &transactionUpdateData{
		userID:              fx.userB.ID,
		previousTransaction: *fx.linkedTx,
		isLinkedTxEdit:      true,
		scenario:            updateChanges{Value: NOT_CHANGED},
		req: &domain.TransactionUpdateRequest{
			Amount: lo.ToPtr(fx.linkedTx.Amount + 5000),
		},
	}

	events := svc.collectSplitUpdatedEvents(ctx, fx.userB.ID, []int{fx.authorTx.ID}, data)
	suite.Require().Len(events, 1, "an amount change must notify the author exactly once")
	suite.Assert().Equal(fx.userA.ID, events[0].RecipientUserID)
	suite.Assert().Equal(fx.userB.ID, events[0].ActorUserID)
	suite.Assert().Equal(domain.NotificationTypeSplitUpdated, events[0].Type)
	suite.Assert().Equal(fx.authorTx.ID, events[0].EntityID)
}

// TestIssue205_PartnerPropagatesEditsToAllInstallments verifies that when the
// partner (to_user) edits their linked transaction with propagation=all on a
// recurring shared expense, the change lands on EVERY installment on the
// partner's side — and the matching settlements on the author's side follow the
// new amount — while the author's own installments stay untouched (#205).
func (suite *TransactionUpdateWithDBTestSuite) TestIssue205_PartnerPropagatesEditsToAllInstallments() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	originalDate := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	const sourceAmount int64 = 10000 // split 50% -> linked/settlement amount = 5000

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: originalDate},
		Description:     "recurring shared expense",
		Amount:          sourceAmount,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// userA's 3 source installments (sorted by installment number).
	userATxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userATxs, 3)

	// userB's 3 linked installments (sorted by installment number).
	userBTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userBTxs, 3, "userB should have 3 linked installments")

	firstLinked := userBTxs[0]
	suite.Require().Equal(int64(5000), firstLinked.Amount)

	// userB edits the first linked installment: new amount + new description, propagation=all.
	const newLinkedAmount int64 = 8000
	newDesc := "userB local note"
	err = suite.Services.Transaction.Update(ctx, firstLinked.ID, userB.ID, &domain.TransactionUpdateRequest{
		Amount:              lo.ToPtr(newLinkedAmount),
		Description:         lo.ToPtr(newDesc),
		PropagationSettings: domain.TransactionPropagationSettingsAll,
	})
	suite.Require().NoError(err)

	// Every userB installment adopts the new amount + description.
	userBAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userBAfter, 3)
	for i, tx := range userBAfter {
		suite.Assert().Equalf(newLinkedAmount, tx.Amount, "userB installment[%d] amount should propagate", i)
		suite.Assert().Equalf(newDesc, tx.Description, "userB installment[%d] description should propagate", i)
	}

	// userA's own installments keep the author's amount and original description.
	userAAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userAAfter, 3)
	for i, tx := range userAAfter {
		suite.Assert().Equalf(sourceAmount, tx.Amount, "userA installment[%d] amount must NOT change", i)
		suite.Assert().Equalf("recurring shared expense", tx.Description, "userA installment[%d] description must NOT change", i)
	}

	// The settlement on EACH author installment follows the partner's new amount.
	for i, srcTx := range userAAfter {
		settlements := suite.settlementsForSource(ctx, srcTx.ID)
		suite.Require().Lenf(settlements, 1, "author installment[%d] should keep exactly one settlement", i)
		suite.Assert().Equalf(newLinkedAmount, settlements[0].Amount, "settlement[%d] amount must follow partner's new amount", i)
	}
}

// TestIssue205_PartnerCategoryEditDoesNotDuplicateInstallments reproduces the
// production bug where the partner (to_user) categorizing ONE installment of a
// linked recurring shared expense spawned duplicate installments for the
// following months. Root cause: the partner's installments each carry their own
// recurrence record (the create path mints one per installment), and the legacy
// drawer sent no propagation_settings; the backend treated empty propagation as
// "propagate", so normalizeInstallments saw a recurrence whose Installments
// total exceeded the single row pointing at it and "filled the gap" with stub
// rows. A linked-tx edit must NEVER create installments (#205).
func (suite *TransactionUpdateWithDBTestSuite) TestIssue205_PartnerCategoryEditDoesNotDuplicateInstallments() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	connection, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)
	categoryA, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	categoryB, err := suite.createTestCategory(ctx, userB) // userB's own category
	suite.Require().NoError(err)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		Date:            domain.Date{Time: time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)},
		Description:     "Conta de Luz",
		Amount:          11006,
		AccountID:       accountA.ID,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      categoryA.ID,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  4,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: connection.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	// userB has 4 linked installments, each with its OWN recurrence record.
	userBBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(userBBefore, 4, "userB should start with exactly 4 linked installments")

	// userB categorizes the SECOND installment with NO propagation_settings —
	// exactly how the legacy linked drawer sent a category-only edit.
	target := userBBefore[1]
	err = suite.Services.Transaction.Update(ctx, target.ID, userB.ID, &domain.TransactionUpdateRequest{
		CategoryID: lo.ToPtr(categoryB.ID),
	})
	suite.Require().NoError(err)

	// No stub installments may be created — userB still has exactly 4.
	userBAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(userBAfter, 4, "categorizing a linked installment must NOT create duplicate installments")

	// userA's side is untouched (4 installments, original category).
	userAAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(userAAfter, 4, "userA installments must be untouched")
}

// TestInstallmentScenario9b: recorrência 4x mensal com split -> remove split da parcela 3
// (propagation=current_and_future, installment > 1, total inalterado).
// Regressão para issue #83: edições de parcela n>1 com current_and_future e total igual
// ao original NÃO devem fragmentar a recorrência nem renumerar as parcelas.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario9b_RemoveSplitPropagationCurrentAndFutureTotalUnchanged() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  4,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 4)

	originalRecurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)
	installment3 := installmentsBefore[2]
	suite.Require().Equal(3, lo.FromPtr(installment3.InstallmentNumber))

	err = suite.Services.Transaction.Update(ctx, installment3.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 3,
			TotalInstallments:  4,
		},
		SplitSettings: []domain.SplitSettings{},
	})
	suite.Require().NoError(err)

	// All 4 userA installments must remain in the SAME recurrence with ORIGINAL numbers.
	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 4, "userA should still have 4 installments")

	for i, t := range installmentsAfter {
		suite.Assert().Equal(i+1, lo.FromPtr(t.InstallmentNumber), "installment numbers must be preserved")
		suite.Assert().Equal(originalRecurrenceID, lo.FromPtr(t.TransactionRecurrenceID),
			"all installments must stay in the original recurrence")
	}

	// Installments 1 and 2 keep the split; 3 and 4 have the split removed.
	for i := range 2 {
		suite.Assert().Len(installmentsAfter[i].LinkedTransactions, 1,
			"installment %d should keep split (to)", i+1)
	}
	for i := 2; i < 4; i++ {
		suite.Assert().Len(installmentsAfter[i].LinkedTransactions, 0,
			"installment %d should have split removed", i+1)
	}

	// Recurrence.Installments must remain 4 — no fragmentation.
	recurrences, err := suite.Repos.TransactionRecurrence.Search(ctx, domain.TransactionRecurrenceFilter{
		UserID: userA.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(recurrences, 1, "no new recurrence should be created")
	suite.Assert().Equal(4, recurrences[0].Installments, "original recurrence Installments must stay 4")
	suite.Assert().Equal(originalRecurrenceID, recurrences[0].ID)

	// userB's 3 and 4 linked transactions must be gone; 1 and 2 remain.
	userBAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(userBAfter, 2, "userB should have only 2 linked transactions left")
	for i, t := range userBAfter {
		suite.Assert().Equal(i+1, lo.FromPtr(t.InstallmentNumber))
	}
}

// TestInstallmentScenario10b: recorrência 4x mensal sem split -> adiciona split na parcela 3
// (propagation=current_and_future, installment > 1, total inalterado).
// Gêmeo do 11, mas sem encolher o total: a recorrência deve permanecer íntegra e os
// installment_numbers preservados.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario10b_AddSplitPropagationCurrentAndFutureTotalUnchanged() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	d := now()

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     "Test transaction",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  4,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 4)

	originalRecurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)
	installment3 := installmentsBefore[2]

	err = suite.Services.Transaction.Update(ctx, installment3.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 3,
			TotalInstallments:  4,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 4, "userA should still have 4 installments")

	for i, t := range installmentsAfter {
		suite.Assert().Equal(i+1, lo.FromPtr(t.InstallmentNumber), "installment numbers must be preserved")
		suite.Assert().Equal(originalRecurrenceID, lo.FromPtr(t.TransactionRecurrenceID),
			"all installments must stay in the original recurrence")
	}

	// Installments 1 and 2 remain without split; 3 and 4 gain split.
	for i := range 2 {
		suite.Assert().Len(installmentsAfter[i].LinkedTransactions, 0,
			"installment %d should have no split", i+1)
	}
	for i := 2; i < 4; i++ {
		suite.Assert().Len(installmentsAfter[i].LinkedTransactions, 1,
			"installment %d should have split", i+1)
	}

	recurrences, err := suite.Repos.TransactionRecurrence.Search(ctx, domain.TransactionRecurrenceFilter{
		UserID: userA.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(recurrences, 1, "no new recurrence should be created for userA")
	suite.Assert().Equal(4, recurrences[0].Installments)
	suite.Assert().Equal(originalRecurrenceID, recurrences[0].ID)

	userBAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(userBAfter, 2, "userB should have 2 linked transactions")
	for i, t := range userBAfter {
		suite.Assert().Equal(i+3, lo.FromPtr(t.InstallmentNumber),
			"userB linked installment numbers must match userA (3 and 4)")
	}
}

// TestInstallmentScenario17: recorrência 4x mensal, edita APENAS a descrição da parcela 3
// (propagation=current_and_future, installment > 1).
// A recorrência deve permanecer intacta, nenhum número de parcela pode ser alterado e
// apenas as descrições das parcelas 3 e 4 devem mudar.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario17_EditDescriptionOnlyPropagationCurrentAndFuture() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	originalDescription := "Original description"
	newDescription := "Updated description"

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     originalDescription,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  4,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 4)

	originalRecurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)
	installment3 := installmentsBefore[2]

	err = suite.Services.Transaction.Update(ctx, installment3.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		Description:         lo.ToPtr(newDescription),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 3,
			TotalInstallments:  4,
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 4)

	for i, t := range installmentsAfter {
		suite.Assert().Equal(i+1, lo.FromPtr(t.InstallmentNumber), "installment numbers must be preserved")
		suite.Assert().Equal(originalRecurrenceID, lo.FromPtr(t.TransactionRecurrenceID),
			"recurrence must remain the same")
	}

	suite.Assert().Equal(originalDescription, installmentsAfter[0].Description, "installment 1 description unchanged")
	suite.Assert().Equal(originalDescription, installmentsAfter[1].Description, "installment 2 description unchanged")
	suite.Assert().Equal(newDescription, installmentsAfter[2].Description, "installment 3 description updated")
	suite.Assert().Equal(newDescription, installmentsAfter[3].Description, "installment 4 description updated")

	recurrences, err := suite.Repos.TransactionRecurrence.Search(ctx, domain.TransactionRecurrenceFilter{
		UserID: userA.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(recurrences, 1, "no new recurrence should be created")
	suite.Assert().Equal(4, recurrences[0].Installments)
}

// TestIssue83_EditDescriptionOnInstallment21Of24: regressão literal do reprodutor
// reportado em https://github.com/mateusdeitos/finance_app/issues/83.
// Recorrência 24x mensal com installments começando em 21 (21,22,23,24). O usuário
// abre a parcela 21, edita APENAS a descrição, propagação "Esta e as próximas".
// Esperado: "21 de 24" continua sendo "21 de 24", recorrência inalterada,
// installment_numbers preservados, descrição aplicada apenas em 21..24.
func (suite *TransactionUpdateWithDBTestSuite) TestIssue83_EditDescriptionOnInstallment21Of24() {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	originalDescription := "Original description"
	newDescription := "Updated description"

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: d},
		Description:     originalDescription,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 21,
			TotalInstallments:  24,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 4, "should have 4 installments (21..24)")

	originalRecurrenceID := lo.FromPtr(installmentsBefore[0].TransactionRecurrenceID)
	installment21 := installmentsBefore[0]
	suite.Require().Equal(21, lo.FromPtr(installment21.InstallmentNumber),
		"first installment should be number 21")

	err = suite.Services.Transaction.Update(ctx, installment21.ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		Description:         lo.ToPtr(newDescription),
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 21,
			TotalInstallments:  24,
		},
	})
	suite.Require().NoError(err)

	installmentsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(installmentsAfter, 4, "still 4 installments after update")

	for i, t := range installmentsAfter {
		expectedNumber := 21 + i
		suite.Assert().Equal(expectedNumber, lo.FromPtr(t.InstallmentNumber),
			"installment %d must keep its original number (no renumbering from 1)", expectedNumber)
		suite.Assert().Equal(originalRecurrenceID, lo.FromPtr(t.TransactionRecurrenceID),
			"installment %d must remain in the original recurrence", expectedNumber)
		suite.Assert().Equal(newDescription, t.Description,
			"installment %d description should be updated", expectedNumber)
	}

	recurrences, err := suite.Repos.TransactionRecurrence.Search(ctx, domain.TransactionRecurrenceFilter{
		UserID: userA.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(recurrences, 1, "no new recurrence should be created")
	suite.Assert().Equal(originalRecurrenceID, recurrences[0].ID, "original recurrence ID preserved")
	suite.Assert().Equal(24, recurrences[0].Installments,
		"recurrence.Installments must remain 24 (no fragmentation)")
}

func (suite *TransactionUpdateWithDBTestSuite) TestUpdateTransferBetweenDifferentUsers_AuthorUpdatesAmount_ToUserStillSeesTransfer() {
	ctx := context.Background()

	// Create 2 fresh users
	author, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	toUser, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	// Create private accounts
	authorAccount, err := suite.createTestAccount(ctx, author)
	suite.Require().NoError(err)

	// Create accepted connection between users
	connection, err := suite.createAcceptedTestUserConnection(ctx, author.ID, toUser.ID, 100)
	suite.Require().NoError(err)

	d := now()

	// Create transfer from author to toUser via connection account
	transferReq := domain.TransactionCreateRequest{
		AccountID:            authorAccount.ID,
		DestinationAccountID: lo.ToPtr(connection.ToAccountID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               10000, // R$ 100,00
		Date:                 domain.Date{Time: d},
		Description:          "Transfer to partner",
	}

	createdID, err := suite.Services.Transaction.Create(ctx, author.ID, &transferReq)
	suite.Require().NoError(err)
	suite.Require().Greater(createdID, 0)

	// Verify initial state: author sees 2 txs (main debit + fromTx credit on shared account)
	authorTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &author.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxs, 2, "author should see 2 transactions (debit + fromTx credit)")

	// toUser sees 1 tx (credit on their shared account)
	toUserTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &toUser.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserTxs, 1, "toUser should see 1 transaction (credit)")
	suite.Assert().Equal(int64(10000), toUserTxs[0].Amount)
	suite.Assert().Equal(domain.TransactionTypeTransfer, toUserTxs[0].Type)
	suite.Assert().Equal(domain.OperationTypeCredit, toUserTxs[0].OperationType)
	suite.Assert().Equal(connection.ToAccountID, toUserTxs[0].AccountID)

	// Update the transfer amount from the author
	newAmount := int64(25000) // R$ 250,00
	err = suite.Services.Transaction.Update(ctx, createdID, author.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(newAmount),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(connection.ToAccountID),
	})
	suite.Require().NoError(err)

	// Verify author's main transaction was updated
	updatedAuthorTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{
		IDs: []int{createdID},
	})
	suite.Require().NoError(err)
	suite.Assert().Equal(newAmount, updatedAuthorTx.Amount, "author main tx amount should be updated")
	suite.Assert().Equal(domain.TransactionTypeTransfer, updatedAuthorTx.Type)
	suite.Assert().Equal(domain.OperationTypeDebit, updatedAuthorTx.OperationType)
	suite.Assert().Equal(authorAccount.ID, updatedAuthorTx.AccountID)

	// Verify toUser's transaction still exists and amount was updated
	toUserTxsAfterUpdate, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &toUser.ID,
	})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserTxsAfterUpdate, 1, "toUser should still see 1 transaction after update")
	suite.Assert().Equal(newAmount, toUserTxsAfterUpdate[0].Amount, "toUser tx amount should be updated")
	suite.Assert().Equal(domain.TransactionTypeTransfer, toUserTxsAfterUpdate[0].Type)
	suite.Assert().Equal(domain.OperationTypeCredit, toUserTxsAfterUpdate[0].OperationType)
	suite.Assert().Equal(connection.ToAccountID, toUserTxsAfterUpdate[0].AccountID)
	suite.Assert().Equal(author.ID, lo.FromPtr(toUserTxsAfterUpdate[0].OriginalUserID), "originalUserID should be the author")

	// Verify author still sees 2 transactions with updated amounts
	authorTxsAfterUpdate, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &author.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxsAfterUpdate, 2, "author should still see 2 transactions after update")

	// Main tx: debit on private account
	suite.Assert().Equal(newAmount, authorTxsAfterUpdate[0].Amount)
	suite.Assert().Equal(domain.OperationTypeDebit, authorTxsAfterUpdate[0].OperationType)
	suite.Assert().Equal(authorAccount.ID, authorTxsAfterUpdate[0].AccountID)

	// fromTx: credit on author's shared account
	suite.Assert().Equal(newAmount, authorTxsAfterUpdate[1].Amount)
	suite.Assert().Equal(domain.OperationTypeCredit, authorTxsAfterUpdate[1].OperationType)
	suite.Assert().Equal(connection.FromAccountID, authorTxsAfterUpdate[1].AccountID)
}

// ── Recurring transfer update tests ──────────────────────────────────────────

// TestRecurringTransfer_CrossUser_UpdateAmount_PropagationAll verifies that
// updating the amount of a recurring cross-user transfer with propagation=all
// preserves recurrence on all parties: author (debit + fromTx) and toUser (toTx).
func (suite *TransactionUpdateWithDBTestSuite) TestRecurringTransfer_CrossUser_UpdateAmount_PropagationAll() {
	ctx := context.Background()

	author, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	toUser, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	authorAccount, err := suite.createTestAccount(ctx, author)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, author.ID, toUser.ID, 100)
	suite.Require().NoError(err)

	d := now()

	createdID, err := suite.Services.Transaction.Create(ctx, author.ID, &domain.TransactionCreateRequest{
		AccountID:            authorAccount.ID,
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               5000,
		Date:                 domain.Date{Time: d},
		Description:          "recurring cross-user transfer",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// Initial: author 6 txs (3 debit + 3 fromTx), toUser 3 txs
	authorTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &author.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxs, 6)

	toUserTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &toUser.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserTxs, 3)
	for _, tx := range toUserTxs {
		suite.Assert().NotNil(tx.TransactionRecurrenceID)
	}

	// Update amount, propagation=all
	newAmount := int64(8000)
	err = suite.Services.Transaction.Update(ctx, createdID, author.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(newAmount),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		PropagationSettings:  domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:   &domain.RecurrenceSettings{Type: domain.RecurrenceTypeMonthly, CurrentInstallment: 1, TotalInstallments: 3},
	})
	suite.Require().NoError(err)

	// Author: still 6 txs, all with recurrence and new amount
	authorTxsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &author.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxsAfter, 6)
	for _, tx := range authorTxsAfter {
		suite.Assert().Equal(newAmount, tx.Amount)
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "author tx recurrence should be preserved")
	}

	// toUser: still 3 txs, all with recurrence and new amount
	toUserTxsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &toUser.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserTxsAfter, 3)
	for _, tx := range toUserTxsAfter {
		suite.Assert().Equal(newAmount, tx.Amount)
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "toUser tx recurrence should be preserved")
		suite.Assert().Equal(domain.OperationTypeCredit, tx.OperationType)
	}
}

// TestRecurringTransfer_SameUser_UpdateAmount_PropagationAll verifies that
// updating a recurring same-user transfer preserves recurrence on both sides.
func (suite *TransactionUpdateWithDBTestSuite) TestRecurringTransfer_SameUser_UpdateAmount_PropagationAll() {
	ctx := context.Background()

	user, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	account1, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)
	account2, err := suite.createTestAccount(ctx, user)
	suite.Require().NoError(err)

	d := now()

	createdID, err := suite.Services.Transaction.Create(ctx, user.ID, &domain.TransactionCreateRequest{
		AccountID:            account1.ID,
		DestinationAccountID: lo.ToPtr(account2.ID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               3000,
		Date:                 domain.Date{Time: d},
		Description:          "recurring same-user transfer",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// Initial: 6 txs (3 debit + 3 credit, all same user)
	txsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(txsBefore, 6)
	for _, tx := range txsBefore {
		suite.Assert().NotNil(tx.TransactionRecurrenceID)
	}

	// Update amount, propagation=all
	newAmount := int64(7000)
	err = suite.Services.Transaction.Update(ctx, createdID, user.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(newAmount),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(account2.ID),
		PropagationSettings:  domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:   &domain.RecurrenceSettings{Type: domain.RecurrenceTypeMonthly, CurrentInstallment: 1, TotalInstallments: 3},
	})
	suite.Require().NoError(err)

	txsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &user.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(txsAfter, 6)
	for _, tx := range txsAfter {
		suite.Assert().Equal(newAmount, tx.Amount)
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "recurrence should be preserved")
	}
}

// TestRecurringTransfer_CrossUser_UpdateAmount_PropagationCurrent verifies that
// updating a single installment of a recurring cross-user transfer only touches
// that installment while preserving recurrence on the updated linked txs.
func (suite *TransactionUpdateWithDBTestSuite) TestRecurringTransfer_CrossUser_UpdateAmount_PropagationCurrent() {
	ctx := context.Background()

	author, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	toUser, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	authorAccount, err := suite.createTestAccount(ctx, author)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, author.ID, toUser.ID, 100)
	suite.Require().NoError(err)

	d := now()

	createdID, err := suite.Services.Transaction.Create(ctx, author.ID, &domain.TransactionCreateRequest{
		AccountID:            authorAccount.ID,
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               2000,
		Date:                 domain.Date{Time: d},
		Description:          "recurring transfer for current-only update",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// Update only installment 1 amount, propagation=current
	newAmount := int64(9999)
	err = suite.Services.Transaction.Update(ctx, createdID, author.ID, &domain.TransactionUpdateRequest{
		Amount:               lo.ToPtr(newAmount),
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(conn.ToAccountID),
		PropagationSettings:  domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings:   &domain.RecurrenceSettings{Type: domain.RecurrenceTypeMonthly, CurrentInstallment: 1, TotalInstallments: 3},
	})
	suite.Require().NoError(err)

	// Author: still 6 txs
	authorTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &author.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxs, 6)

	// All author txs keep recurrence
	for _, tx := range authorTxs {
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "author tx recurrence must be preserved")
	}

	// Updated installment has new amount
	mainTx, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{createdID}})
	suite.Require().NoError(err)
	suite.Assert().Equal(newAmount, mainTx.Amount)
	suite.Assert().Len(mainTx.LinkedTransactions, 2, "main tx should have fromTx + toTx")
	for _, lt := range mainTx.LinkedTransactions {
		suite.Assert().Equal(newAmount, lt.Amount, "linked tx amount should be updated")
		suite.Assert().NotNil(lt.TransactionRecurrenceID, "linked tx recurrence should be preserved")
	}

	// toUser: still 3 txs, all with recurrence
	toUserTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &toUser.ID,
		SortBy: &domain.SortBy{Field: "id", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Assert().Len(toUserTxs, 3)

	// Only installment 1 updated, installments 2+3 keep original amount
	updatedCount := 0
	originalCount := 0
	for _, tx := range toUserTxs {
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "toUser tx recurrence should be preserved")
		if tx.Amount == newAmount {
			updatedCount++
		} else if tx.Amount == 2000 {
			originalCount++
		}
	}
	suite.Assert().Equal(1, updatedCount, "only 1 toUser installment should have new amount")
	suite.Assert().Equal(2, originalCount, "2 toUser installments should keep original amount")
}

// TestRecurringTransfer_CrossUser_ChangeDestination_PropagationAll verifies that
// changing the destination of a recurring cross-user transfer to a different user
// preserves recurrence and creates linked txs for the new partner.
func (suite *TransactionUpdateWithDBTestSuite) TestRecurringTransfer_CrossUser_ChangeDestination_PropagationAll() {
	ctx := context.Background()

	author, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userC, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	authorAccount, err := suite.createTestAccount(ctx, author)
	suite.Require().NoError(err)
	connAB, err := suite.createAcceptedTestUserConnection(ctx, author.ID, userB.ID, 50)
	suite.Require().NoError(err)
	connAC, err := suite.createAcceptedTestUserConnection(ctx, author.ID, userC.ID, 50)
	suite.Require().NoError(err)

	d := now()

	createdID, err := suite.Services.Transaction.Create(ctx, author.ID, &domain.TransactionCreateRequest{
		AccountID:            authorAccount.ID,
		DestinationAccountID: lo.ToPtr(connAB.ToAccountID),
		TransactionType:      domain.TransactionTypeTransfer,
		Amount:               4000,
		Date:                 domain.Date{Time: d},
		Description:          "transfer to userB",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
	})
	suite.Require().NoError(err)

	// userB has 3 txs
	userBTxsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(userBTxsBefore, 3)

	// Change destination to userC, propagation=all
	err = suite.Services.Transaction.Update(ctx, createdID, author.ID, &domain.TransactionUpdateRequest{
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(connAC.ToAccountID),
		PropagationSettings:  domain.TransactionPropagationSettingsAll,
		RecurrenceSettings:   &domain.RecurrenceSettings{Type: domain.RecurrenceTypeMonthly, CurrentInstallment: 1, TotalInstallments: 3},
	})
	suite.Require().NoError(err)

	// userB: 0 txs (all deleted)
	userBTxsAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(userBTxsAfter, 0, "userB should have no txs after destination change")

	// userC: 3 txs with recurrence
	userCTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userC.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(userCTxs, 3, "userC should have 3 installments")
	for _, tx := range userCTxs {
		suite.Assert().Equal(int64(4000), tx.Amount)
		suite.Assert().Equal(domain.OperationTypeCredit, tx.OperationType)
		suite.Assert().Equal(connAC.ToAccountID, tx.AccountID)
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "userC tx recurrence should exist")
	}

	// Author: still 6 txs (3 debit + 3 fromTx on connAC), all with recurrence
	authorTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &author.ID})
	suite.Require().NoError(err)
	suite.Assert().Len(authorTxs, 6)
	for _, tx := range authorTxs {
		suite.Assert().NotNil(tx.TransactionRecurrenceID, "author tx recurrence should be preserved")
	}
}

// ─── Recurring split + custom settlement date propagation tests ────────────────
//
// These cover the regression where a custom split date supplied on update is
// applied verbatim to every affected installment's settlement, instead of being
// incremented per installment the same way the parent transaction date is.
//
// Setup shared by the three tests below: 2 connected users, 3 monthly
// installments of a shared expense (50/50, no custom date yet). Each test then
// updates one installment with a SplitSettings.Date and a different
// PropagationSettings, asserting the settlements that fall inside the
// propagation window get correctly-incremented dates.

type recurringSplitSettlementSetup struct {
	userA        *domain.User
	userB        *domain.User
	conn         *domain.UserConnection
	accountA     *domain.Account
	installments []*domain.Transaction
	baseDate     time.Time
}

func (suite *TransactionUpdateWithDBTestSuite) setupRecurringSharedExpense3x() *recurringSplitSettlementSetup {
	ctx := context.Background()
	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	accountA, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)
	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)
	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	baseDate := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		AccountID:       accountA.ID,
		CategoryID:      category.ID,
		TransactionType: domain.TransactionTypeExpense,
		Amount:          100,
		Date:            domain.Date{Time: baseDate},
		Description:     "shared expense",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Percentage: lo.ToPtr(50)},
		},
	})
	suite.Require().NoError(err)

	installments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &userA.ID,
		AccountIDs: []int{accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installments, 3)

	return &recurringSplitSettlementSetup{
		userA:        userA,
		userB:        userB,
		conn:         conn,
		accountA:     accountA,
		installments: installments,
		baseDate:     baseDate,
	}
}

// settlementByInstallment returns the settlement created for each installment,
// keyed by installment_number.
func (suite *TransactionUpdateWithDBTestSuite) settlementByInstallment(ctx context.Context, installments []*domain.Transaction) map[int]*domain.Settlement {
	suite.T().Helper()
	out := make(map[int]*domain.Settlement, len(installments))
	for _, inst := range installments {
		settlements := suite.settlementsForSource(ctx, inst.ID)
		suite.Require().Lenf(settlements, 1, "installment %d should have exactly 1 settlement", lo.FromPtr(inst.InstallmentNumber))
		out[lo.FromPtr(inst.InstallmentNumber)] = settlements[0]
	}
	return out
}

// TestUpdateRecurringSplitCustomDate_PropagationAll: setting a custom split date
// while propagating to ALL installments must increment the date per installment.
func (suite *TransactionUpdateWithDBTestSuite) TestUpdateRecurringSplitCustomDate_PropagationAll() {
	ctx := context.Background()
	s := suite.setupRecurringSharedExpense3x()

	customSplitDate := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)

	// Edit installment 1 with PropagationSettings=all
	err := suite.Services.Transaction.Update(ctx, s.installments[0].ID, s.userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: s.conn.ID, Percentage: lo.ToPtr(50), Date: &domain.Date{Time: customSplitDate}},
		},
	})
	suite.Require().NoError(err)

	updatedInstallments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &s.userA.ID,
		AccountIDs: []int{s.accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(updatedInstallments, 3)

	settlements := suite.settlementByInstallment(ctx, updatedInstallments)

	for i := 1; i <= 3; i++ {
		expected := clampToEndOfMonth(customSplitDate, customSplitDate.Year(), customSplitDate.Month()+time.Month(i-1))
		suite.Assert().Equalf(expected, settlements[i].Date,
			"propagation=all: installment %d settlement date should be customSplitDate + %d months (%v), got %v",
			i, i-1, expected, settlements[i].Date)
	}
}

// TestUpdateRecurringSplitCustomDate_PropagationCurrent: setting a custom split
// date with PropagationSettings=current must only touch the target
// installment's settlement; the other two settlements stay anchored to the
// original transaction dates (no custom date applied).
func (suite *TransactionUpdateWithDBTestSuite) TestUpdateRecurringSplitCustomDate_PropagationCurrent() {
	ctx := context.Background()
	s := suite.setupRecurringSharedExpense3x()

	// Snapshot pre-update settlement dates for installments 1 and 3 (must stay)
	preInstallments := s.installments
	preSettlements := suite.settlementByInstallment(ctx, preInstallments)
	settlement1Date := preSettlements[1].Date
	settlement3Date := preSettlements[3].Date

	customSplitDate := time.Date(2026, 5, 6, 0, 0, 0, 0, time.UTC)

	// Edit installment 2 (May) with PropagationSettings=current
	err := suite.Services.Transaction.Update(ctx, s.installments[1].ID, s.userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrent,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: s.conn.ID, Percentage: lo.ToPtr(50), Date: &domain.Date{Time: customSplitDate}},
		},
	})
	suite.Require().NoError(err)

	updatedInstallments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &s.userA.ID,
		AccountIDs: []int{s.accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(updatedInstallments, 3)

	settlements := suite.settlementByInstallment(ctx, updatedInstallments)

	suite.Assert().Equal(settlement1Date, settlements[1].Date,
		"propagation=current: installment 1 settlement date must be unchanged")
	suite.Assert().Equal(customSplitDate, settlements[2].Date,
		"propagation=current: installment 2 settlement date must equal the custom date")
	suite.Assert().Equal(settlement3Date, settlements[3].Date,
		"propagation=current: installment 3 settlement date must be unchanged")
}

// TestUpdateRecurringSplitCustomDate_PropagationCurrentAndFuture: setting a
// custom split date with PropagationSettings=current_and_future on installment
// 2 must increment the custom date for installments 2 and 3 while leaving
// installment 1 untouched.
func (suite *TransactionUpdateWithDBTestSuite) TestUpdateRecurringSplitCustomDate_PropagationCurrentAndFuture() {
	ctx := context.Background()
	s := suite.setupRecurringSharedExpense3x()

	preSettlements := suite.settlementByInstallment(ctx, s.installments)
	settlement1DateBefore := preSettlements[1].Date

	customSplitDate := time.Date(2026, 5, 6, 0, 0, 0, 0, time.UTC)

	// Edit installment 2 with PropagationSettings=current_and_future. Keep
	// type/total unchanged so the recurrence is preserved (per InstallmentScenario10b
	// rule: pure attribute propagation does not fragment the recurrence).
	err := suite.Services.Transaction.Update(ctx, s.installments[1].ID, s.userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsCurrentAndFuture,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 2,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: s.conn.ID, Percentage: lo.ToPtr(50), Date: &domain.Date{Time: customSplitDate}},
		},
	})
	suite.Require().NoError(err)

	updatedInstallments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &s.userA.ID,
		AccountIDs: []int{s.accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(updatedInstallments, 3)

	settlements := suite.settlementByInstallment(ctx, updatedInstallments)

	suite.Assert().Equal(settlement1DateBefore, settlements[1].Date,
		"propagation=current_and_future: installment 1 settlement date must be unchanged")

	// installment 2 -> customSplitDate, installment 3 -> customSplitDate + 1 month
	suite.Assert().Equal(customSplitDate, settlements[2].Date,
		"propagation=current_and_future: installment 2 settlement date should equal customSplitDate")

	expected3 := clampToEndOfMonth(customSplitDate, customSplitDate.Year(), customSplitDate.Month()+1)
	suite.Assert().Equalf(expected3, settlements[3].Date,
		"propagation=current_and_future: installment 3 settlement date should be customSplitDate + 1 month (%v), got %v",
		expected3, settlements[3].Date)
}

// TestUpdateRecurringSplitCustomDate_PropagationAll_NegativeDiff covers the
// case where the user moves the settlement date BEFORE the parent transaction
// date. The same diff (negative duration) must apply to every installment.
func (suite *TransactionUpdateWithDBTestSuite) TestUpdateRecurringSplitCustomDate_PropagationAll_NegativeDiff() {
	ctx := context.Background()
	s := suite.setupRecurringSharedExpense3x()

	// Setup uses baseDate = Apr 1; pick a custom date 5 days BEFORE that.
	customSplitDate := time.Date(2026, 3, 27, 0, 0, 0, 0, time.UTC)

	err := suite.Services.Transaction.Update(ctx, s.installments[0].ID, s.userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  3,
		},
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: s.conn.ID, Percentage: lo.ToPtr(50), Date: &domain.Date{Time: customSplitDate}},
		},
	})
	suite.Require().NoError(err)

	updatedInstallments, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &s.userA.ID,
		AccountIDs: []int{s.accountA.ID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(updatedInstallments, 3)

	settlements := suite.settlementByInstallment(ctx, updatedInstallments)

	// Expected: each settlement = installment.Date - 5 days
	// installment 1 (Apr 1) → Mar 27, installment 2 (May 1) → Apr 26, installment 3 (Jun 1) → May 27
	expectedDates := []time.Time{
		time.Date(2026, 3, 27, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 26, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 5, 27, 0, 0, 0, 0, time.UTC),
	}
	for i, expected := range expectedDates {
		suite.Assert().Equalf(expected, settlements[i+1].Date,
			"installment %d settlement date should be %v (parent date - 5 days), got %v",
			i+1, expected, settlements[i+1].Date)
	}
}

// TestUpdate_ExpenseOnSharedAccount_DoesNotCreateSettlement is a regression test
// for the bug where editing an expense created directly on a shared (connection)
// account would wrongly create a Settlement. Shared-account transactions mirror
// to the partner via a linked transaction only — they never produce settlements
// (same invariant enforced at Create-time in transaction_create.go:252).
//
// The update payload mirrors what UpdateTransactionDrawer.tsx ships: it derives
// `split_settings` from the existing linked transactions so the backend keeps
// the shared-account mirror intact (otherwise the "split removed" scenario
// would tear the partner's linked tx down on every edit — that's a separate
// bug outside this PR's scope, but the user-facing repro path goes through the
// "split kept" branch where syncSettlementsForTransaction runs with a non-empty
// LinkedTransactions slice and previously created a stray settlement).
func (suite *TransactionUpdateWithDBTestSuite) TestUpdate_ExpenseOnSharedAccount_DoesNotCreateSettlement() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	txID, err := suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeExpense,
		AccountID:       conn.FromAccountID,
		CategoryID:      category.ID,
		Amount:          1000,
		Date:            domain.Date{Time: d},
		Description:     "shared account expense",
	})
	suite.Require().NoError(err)

	// Sanity: create flow leaves no settlements behind.
	pre, err := suite.Repos.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{txID},
	})
	suite.Require().NoError(err)
	suite.Require().Empty(pre, "shared account expense should not create settlements at create time")

	// Edit amount — this triggers shouldSyncSettlementsOnUpdate == true. The
	// split_settings entry mirrors the frontend, which always re-sends the
	// existing partner connection to signal "split unchanged".
	err = suite.Services.Transaction.Update(ctx, txID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		Amount:              lo.ToPtr(int64(1500)),
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Amount: lo.ToPtr(int64(1000))},
		},
	})
	suite.Require().NoError(err)

	after, err := suite.Repos.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{txID},
	})
	suite.Require().NoError(err)
	suite.Assert().Empty(after, "editing a shared-account expense must not create a settlement")

	// Partner's linked tx must survive the edit (still on the connection's
	// to-side account).
	partnerTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userB.ID,
	})
	suite.Require().NoError(err)
	suite.Require().Len(partnerTxs, 1)
	suite.Assert().Equal(conn.ToAccountID, partnerTxs[0].AccountID)

	// Edit a second time to ensure no settlement gets accumulated across edits.
	err = suite.Services.Transaction.Update(ctx, txID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		Amount:              lo.ToPtr(int64(2000)),
		SplitSettings: []domain.SplitSettings{
			{ConnectionID: conn.ID, Amount: lo.ToPtr(int64(1000))},
		},
	})
	suite.Require().NoError(err)

	after2, err := suite.Repos.Settlement.Search(ctx, domain.SettlementFilter{
		SourceTransactionIDs: []int{txID},
	})
	suite.Require().NoError(err)
	suite.Assert().Empty(after2, "second edit of a shared-account expense must still not create a settlement")
}

func (suite *TransactionUpdateWithDBTestSuite) TestUpdate_TypeChangeOnSharedAccount_FlipsSourceAndMirror() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	txID, err := suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeExpense,
		AccountID:       conn.FromAccountID,
		CategoryID:      category.ID,
		Amount:          1000,
		Date:            domain.Date{Time: d},
		Description:     "shared account expense",
	})
	suite.Require().NoError(err)

	// Sanity: the mirror on the partner's connection account is an inverted income.
	partnerBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Require().Len(partnerBefore, 1)
	suite.Assert().Equal(domain.TransactionTypeIncome, partnerBefore[0].Type)
	suite.Assert().Equal(domain.OperationTypeCredit, partnerBefore[0].OperationType)

	// Change the shared-account transaction type from expense to income.
	err = suite.Services.Transaction.Update(ctx, txID, userA.ID, &domain.TransactionUpdateRequest{
		TransactionType: lo.ToPtr(domain.TransactionTypeIncome),
	})
	suite.Require().NoError(err)

	// Author's source flips to income/credit.
	source, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{txID}})
	suite.Require().NoError(err)
	suite.Assert().Equal(domain.TransactionTypeIncome, source.Type)
	suite.Assert().Equal(domain.OperationTypeCredit, source.OperationType)

	// Partner's mirror flips to the inverted type: expense/debit.
	partnerAfter, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{UserID: &userB.ID})
	suite.Require().NoError(err)
	suite.Require().Len(partnerAfter, 1, "mirror must survive the type change")
	suite.Assert().Equal(domain.TransactionTypeExpense, partnerAfter[0].Type)
	suite.Assert().Equal(domain.OperationTypeDebit, partnerAfter[0].OperationType)
	suite.Assert().Equal(conn.ToAccountID, partnerAfter[0].AccountID)
	suite.Assert().Equal(int64(1000), partnerAfter[0].Amount, "mirror amount must stay in sync")
}

func (suite *TransactionUpdateWithDBTestSuite) TestUpdate_TypeChangeToTransferOnSharedAccount_IsRejected() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	privateAccount, err := suite.createTestAccount(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	txID, err := suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeExpense,
		AccountID:       conn.FromAccountID,
		CategoryID:      category.ID,
		Amount:          1000,
		Date:            domain.Date{Time: d},
		Description:     "shared account expense",
	})
	suite.Require().NoError(err)

	err = suite.Services.Transaction.Update(ctx, txID, userA.ID, &domain.TransactionUpdateRequest{
		TransactionType:      lo.ToPtr(domain.TransactionTypeTransfer),
		DestinationAccountID: lo.ToPtr(privateAccount.ID),
	})
	suite.Require().Error(err)
	suite.Assert().ErrorIs(err, pkgErrors.ErrTransferNotAllowedOnSharedAccount)

	// The transaction type must be unchanged.
	source, err := suite.Repos.Transaction.SearchOne(ctx, domain.TransactionFilter{IDs: []int{txID}})
	suite.Require().NoError(err)
	suite.Assert().Equal(domain.TransactionTypeExpense, source.Type)
}

// TestInstallmentScenario18_SharedAccount_StandaloneToRecurrence_MirrorsNewInstallments
// is a regression test for an edit that turns a standalone shared-account
// transaction into installments: the installments the edit creates used to be
// persisted without the partner's inverted mirror, because the mirror was only
// built for split settings (which shared accounts never carry). The partner then
// saw only the first installment, and the two sides' balances drifted apart.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario18_SharedAccount_StandaloneToRecurrence_MirrorsNewInstallments() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	txID, err := suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeExpense,
		AccountID:       conn.FromAccountID,
		CategoryID:      category.ID,
		Amount:          2400,
		Date:            domain.Date{Time: d},
		Description:     "shared account standalone",
	})
	suite.Require().NoError(err)

	// Same payload shape the frontend ships for a shared-account edit: no split
	// settings (they are never seeded for connection accounts).
	err = suite.Services.Transaction.Update(ctx, txID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  2,
		},
	})
	suite.Require().NoError(err)

	suite.requireSharedAccountMirrorsForEveryInstallment(ctx, conn, userA.ID, userB.ID, 2, 2400)
}

// TestInstallmentScenario18b_SharedAccount_IncreaseInstallments_MirrorsNewInstallments
// covers the same gap when the shared-account transaction already has
// installments and the edit raises the installment count.
func (suite *TransactionUpdateWithDBTestSuite) TestInstallmentScenario18b_SharedAccount_IncreaseInstallments_MirrorsNewInstallments() {
	ctx := context.Background()

	userA, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)
	userB, err := suite.createTestUser(ctx)
	suite.Require().NoError(err)

	conn, err := suite.createAcceptedTestUserConnection(ctx, userA.ID, userB.ID, 50)
	suite.Require().NoError(err)

	category, err := suite.createTestCategory(ctx, userA)
	suite.Require().NoError(err)

	d := now()
	_, err = suite.Services.Transaction.Create(ctx, userA.ID, &domain.TransactionCreateRequest{
		TransactionType: domain.TransactionTypeExpense,
		AccountID:       conn.FromAccountID,
		CategoryID:      category.ID,
		Amount:          1000,
		Date:            domain.Date{Time: d},
		Description:     "shared account recurring",
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  2,
		},
	})
	suite.Require().NoError(err)

	installmentsBefore, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &userA.ID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(installmentsBefore, 2)

	err = suite.Services.Transaction.Update(ctx, installmentsBefore[0].ID, userA.ID, &domain.TransactionUpdateRequest{
		PropagationSettings: domain.TransactionPropagationSettingsAll,
		RecurrenceSettings: &domain.RecurrenceSettings{
			Type:               domain.RecurrenceTypeMonthly,
			CurrentInstallment: 1,
			TotalInstallments:  4,
		},
	})
	suite.Require().NoError(err)

	suite.requireSharedAccountMirrorsForEveryInstallment(ctx, conn, userA.ID, userB.ID, 4, 1000)
}

// requireSharedAccountMirrorsForEveryInstallment asserts the shared-account
// invariant across a whole series: each of the author's installments on the
// connection account has exactly one inverted mirror on the partner's connection
// account, with the same amount, date and installment number, all mirrors share
// one partner recurrence sized to the series, and no settlement exists.
func (suite *TransactionUpdateWithDBTestSuite) requireSharedAccountMirrorsForEveryInstallment(
	ctx context.Context,
	conn *domain.UserConnection,
	authorID, partnerID, expectedInstallments int,
	amount int64,
) {
	authorTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID:     &authorID,
		AccountIDs: []int{conn.FromAccountID},
		SortBy:     &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(authorTxs, expectedInstallments, "author installments")

	partnerTxs, err := suite.Repos.Transaction.Search(ctx, domain.TransactionFilter{
		UserID: &partnerID,
		SortBy: &domain.SortBy{Field: "installment_number", Order: domain.SortOrderAsc},
	})
	suite.Require().NoError(err)
	suite.Require().Len(partnerTxs, expectedInstallments, "partner must have one mirror per installment")

	partnerRecurrenceID := lo.FromPtr(partnerTxs[0].TransactionRecurrenceID)
	suite.Require().NotZero(partnerRecurrenceID, "partner mirrors must belong to a recurrence")

	authorTxIDs := make([]int, 0, len(authorTxs))
	for i := range authorTxs {
		author := authorTxs[i]
		mirror := partnerTxs[i]
		authorTxIDs = append(authorTxIDs, author.ID)

		suite.Assert().Equal(i+1, lo.FromPtr(author.InstallmentNumber), "author installment_number[%d]", i)
		suite.Require().Len(author.LinkedTransactions, 1, "author installment %d must link to its mirror", i+1)
		suite.Assert().Equal(mirror.ID, author.LinkedTransactions[0].ID, "author installment %d links to the partner mirror", i+1)

		suite.Assert().Equal(i+1, lo.FromPtr(mirror.InstallmentNumber), "mirror installment_number[%d]", i)
		suite.Assert().Equal(conn.ToAccountID, mirror.AccountID, "mirror[%d] lives on the partner's connection account", i)
		suite.Assert().Equal(domain.TransactionTypeIncome, mirror.Type, "mirror[%d] is the inverted type", i)
		suite.Assert().Equal(domain.OperationTypeCredit, mirror.OperationType, "mirror[%d] is the inverted operation", i)
		suite.Assert().Equal(amount, mirror.Amount, "mirror[%d] amount matches the author's", i)
		suite.Assert().Equal(author.Date, mirror.Date, "mirror[%d] date matches the author's installment", i)
		suite.Assert().Equal(authorID, lo.FromPtr(mirror.OriginalUserID), "mirror[%d] original user is the author", i)
		suite.Assert().Equal(partnerRecurrenceID, lo.FromPtr(mirror.TransactionRecurrenceID), "mirror[%d] joins the partner's recurrence", i)
	}

	suite.Require().NotNil(partnerTxs[0].TransactionRecurrence)
	suite.Assert().Equal(expectedInstallments, partnerTxs[0].TransactionRecurrence.Installments, "partner recurrence sized to the series")

	settlements, err := suite.Repos.Settlement.Search(ctx, domain.SettlementFilter{SourceTransactionIDs: authorTxIDs})
	suite.Require().NoError(err)
	suite.Assert().Empty(settlements, "shared-account installments never produce settlements")
}

func TestTransactionUpdateWithDB(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	suite.Run(t, new(TransactionUpdateWithDBTestSuite))
}
