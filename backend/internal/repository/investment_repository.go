package repository

import (
	"context"
	"errors"
	"time"

	"github.com/finance_app/backend/internal/domain"
	"github.com/finance_app/backend/internal/entity"
	"gorm.io/gorm"
)

// ErrInvestmentAssetDuplicateName converts the (account_id, LOWER(name)) unique
// index violation into a sentinel the service maps to a tagged error.
var ErrInvestmentAssetDuplicateName = errors.New("investment asset duplicate name")

type investmentRepository struct {
	db *gorm.DB
}

func NewInvestmentRepository(db *gorm.DB) InvestmentRepository {
	return &investmentRepository{db: db}
}

func (r *investmentRepository) CreateAsset(ctx context.Context, asset *domain.InvestmentAsset) (*domain.InvestmentAsset, error) {
	ent := entity.InvestmentAssetFromDomain(asset)
	if err := GetTxFromContext(ctx, r.db).Create(ent).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrInvestmentAssetDuplicateName
		}
		return nil, err
	}
	return ent.ToDomain(), nil
}

func (r *investmentRepository) UpdateAsset(ctx context.Context, asset *domain.InvestmentAsset) error {
	ent := entity.InvestmentAssetFromDomain(asset)
	err := GetTxFromContext(ctx, r.db).
		Model(&entity.InvestmentAsset{}).
		Where("id = ?", asset.ID).
		Updates(map[string]any{
			"name":             ent.Name,
			"asset_type":       ent.AssetType,
			"broker":           ent.Broker,
			"initial_balance":  ent.InitialBalance,
			"initial_quantity": ent.InitialQuantity,
			"updated_at":       time.Now(),
		}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrInvestmentAssetDuplicateName
	}
	return err
}

func (r *investmentRepository) DeleteAsset(ctx context.Context, id int) error {
	return GetTxFromContext(ctx, r.db).Delete(&entity.InvestmentAsset{}, id).Error
}

// assetSummaryRow is the per-asset aggregate of non-deleted movements.
type assetSummaryRow struct {
	AssetID       int
	Contributions int64
	Withdrawals   int64
	Appreciation  int64
	Depreciation  int64
	Dividends     int64
	QuantityDelta float64
}

func (r *investmentRepository) SearchAssets(ctx context.Context, options domain.InvestmentAssetSearchOptions) ([]*domain.InvestmentAsset, error) {
	db := GetTxFromContext(ctx, r.db)

	query := db.Model(&entity.InvestmentAsset{})
	if len(options.IDs) > 0 {
		query = query.Where("investment_assets.id IN ?", options.IDs)
	}
	if len(options.UserIDs) > 0 {
		query = query.Where("investment_assets.user_id IN ?", options.UserIDs)
	}
	if len(options.AccountIDs) > 0 {
		query = query.Where("investment_assets.account_id IN ?", options.AccountIDs)
	}

	var ents []entity.InvestmentAsset
	if err := query.Order("investment_assets.name ASC").Order("investment_assets.id ASC").Find(&ents).Error; err != nil {
		return nil, err
	}
	if len(ents) == 0 {
		return []*domain.InvestmentAsset{}, nil
	}

	ids := make([]int, len(ents))
	for i := range ents {
		ids[i] = ents[i].ID
	}

	var rows []assetSummaryRow
	err := db.Raw(`
		SELECT
			m.asset_id,
			COALESCE(SUM(t.amount) FILTER (WHERE m.kind = ?), 0) AS contributions,
			COALESCE(SUM(t.amount) FILTER (WHERE m.kind = ?), 0) AS withdrawals,
			COALESCE(SUM(t.amount) FILTER (WHERE m.kind = ?), 0) AS appreciation,
			COALESCE(SUM(t.amount) FILTER (WHERE m.kind = ?), 0) AS depreciation,
			COALESCE(SUM(t.amount) FILTER (WHERE m.kind = ?), 0) AS dividends,
			COALESCE(SUM(
				CASE
					WHEN m.kind = ? THEN COALESCE(m.quantity, 0)
					WHEN m.kind = ? THEN -COALESCE(m.quantity, 0)
					ELSE 0
				END
			), 0)::float8 AS quantity_delta
		FROM investment_movements m
		JOIN transactions t ON t.id = m.transaction_id AND t.deleted_at IS NULL
		WHERE m.asset_id IN ?
		GROUP BY m.asset_id`,
		domain.InvestmentMovementKindContribution,
		domain.InvestmentMovementKindWithdrawal,
		domain.InvestmentMovementKindAppreciation,
		domain.InvestmentMovementKindDepreciation,
		domain.InvestmentMovementKindDividend,
		domain.InvestmentMovementKindContribution,
		domain.InvestmentMovementKindWithdrawal,
		ids,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	byAsset := make(map[int]assetSummaryRow, len(rows))
	for _, row := range rows {
		byAsset[row.AssetID] = row
	}

	result := make([]*domain.InvestmentAsset, len(ents))
	for i := range ents {
		asset := ents[i].ToDomain()
		row := byAsset[asset.ID]
		asset.Summary = &domain.InvestmentAssetSummary{
			CurrentBalance: asset.InitialBalance + row.Contributions + row.Appreciation - row.Withdrawals - row.Depreciation,
			Quantity:       asset.InitialQuantity + row.QuantityDelta,
			Contributions:  row.Contributions,
			Withdrawals:    row.Withdrawals,
			Appreciation:   row.Appreciation,
			Depreciation:   row.Depreciation,
			Dividends:      row.Dividends,
		}
		result[i] = asset
	}
	return result, nil
}

func (r *investmentRepository) CreateMovement(ctx context.Context, movement *domain.InvestmentMovement) (*domain.InvestmentMovement, error) {
	ent := entity.InvestmentMovementFromDomain(movement)
	if err := GetTxFromContext(ctx, r.db).Create(ent).Error; err != nil {
		return nil, err
	}
	return ent.ToDomain(), nil
}

type movementRow struct {
	ID                   int
	AssetID              int
	TransactionID        int
	Kind                 string
	Quantity             *float64
	CreatedAt            *time.Time
	Amount               int64
	Date                 time.Time
	Description          string
	CounterpartAccountID *int
}

func (r *investmentRepository) SearchMovements(ctx context.Context, options domain.InvestmentMovementSearchOptions) ([]*domain.InvestmentMovement, error) {
	// Counterpart account: for a contribution the returned (source) transaction
	// lives on the origin account; for a withdrawal it lives on the investment
	// account and the destination is its linked credit leg.
	query := GetTxFromContext(ctx, r.db).
		Table("investment_movements AS m").
		Select(`m.id, m.asset_id, m.transaction_id, m.kind, m.quantity::float8 AS quantity, m.created_at,
			t.amount, t.date, t.description,
			CASE
				WHEN m.kind = ? THEN t.account_id
				WHEN m.kind = ? THEN (
					SELECT lt.account_id
					FROM linked_transactions l
					JOIN transactions lt ON lt.id = l.linked_transaction_id AND lt.deleted_at IS NULL
					WHERE l.transaction_id = t.id
					ORDER BY lt.id
					LIMIT 1
				)
			END AS counterpart_account_id`,
			domain.InvestmentMovementKindContribution,
			domain.InvestmentMovementKindWithdrawal,
		).
		Joins("JOIN transactions t ON t.id = m.transaction_id AND t.deleted_at IS NULL")

	if len(options.IDs) > 0 {
		query = query.Where("m.id IN ?", options.IDs)
	}
	if len(options.AssetIDs) > 0 {
		query = query.Where("m.asset_id IN ?", options.AssetIDs)
	}

	var rows []movementRow
	if err := query.Order("t.date DESC").Order("m.id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]*domain.InvestmentMovement, len(rows))
	for i, row := range rows {
		result[i] = &domain.InvestmentMovement{
			ID:                   row.ID,
			AssetID:              row.AssetID,
			TransactionID:        row.TransactionID,
			Kind:                 domain.InvestmentMovementKind(row.Kind),
			Quantity:             row.Quantity,
			CreatedAt:            row.CreatedAt,
			Amount:               row.Amount,
			Date:                 row.Date,
			Description:          row.Description,
			CounterpartAccountID: row.CounterpartAccountID,
		}
	}
	return result, nil
}

func (r *investmentRepository) DeleteMovement(ctx context.Context, id int) error {
	return GetTxFromContext(ctx, r.db).Delete(&entity.InvestmentMovement{}, id).Error
}

func (r *investmentRepository) SetAccountType(ctx context.Context, accountID int, accountType domain.AccountType) error {
	return GetTxFromContext(ctx, r.db).
		Model(&entity.Account{}).
		Where("id = ?", accountID).
		Updates(map[string]any{"account_type": string(accountType), "updated_at": time.Now()}).Error
}
