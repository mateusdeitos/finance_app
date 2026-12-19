package entity

import (
	"time"

	"github.com/finance_app/backend/internal/domain"
	"gorm.io/gorm"
)

// InvestmentAsset is the GORM entity for the investment_assets table.
type InvestmentAsset struct {
	ID              int `gorm:"primaryKey;autoIncrement"`
	UserID          int
	AccountID       int
	Name            string
	AssetType       string
	Broker          *string
	InitialBalance  int64
	InitialInvested int64
	InitialQuantity float64
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}

func (InvestmentAsset) TableName() string { return "investment_assets" }

func (InvestmentAsset) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	tx.Statement.SetColumn("created_at", now)
	tx.Statement.SetColumn("updated_at", now)
	return nil
}

func (a *InvestmentAsset) ToDomain() *domain.InvestmentAsset {
	return &domain.InvestmentAsset{
		ID:              a.ID,
		UserID:          a.UserID,
		AccountID:       a.AccountID,
		Name:            a.Name,
		AssetType:       domain.InvestmentAssetType(a.AssetType),
		Broker:          a.Broker,
		InitialBalance:  a.InitialBalance,
		InitialInvested: a.InitialInvested,
		InitialQuantity: a.InitialQuantity,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

func InvestmentAssetFromDomain(d *domain.InvestmentAsset) *InvestmentAsset {
	return &InvestmentAsset{
		ID:              d.ID,
		UserID:          d.UserID,
		AccountID:       d.AccountID,
		Name:            d.Name,
		AssetType:       string(d.AssetType),
		Broker:          d.Broker,
		InitialBalance:  d.InitialBalance,
		InitialInvested: d.InitialInvested,
		InitialQuantity: d.InitialQuantity,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

// InvestmentMovement is the GORM entity for the investment_movements table.
type InvestmentMovement struct {
	ID            int `gorm:"primaryKey;autoIncrement"`
	AssetID       int
	TransactionID int
	Kind          string
	Quantity      *float64
	CreatedAt     *time.Time
}

func (InvestmentMovement) TableName() string { return "investment_movements" }

func (InvestmentMovement) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("created_at", time.Now())
	return nil
}

func InvestmentMovementFromDomain(d *domain.InvestmentMovement) *InvestmentMovement {
	return &InvestmentMovement{
		ID:            d.ID,
		AssetID:       d.AssetID,
		TransactionID: d.TransactionID,
		Kind:          string(d.Kind),
		Quantity:      d.Quantity,
		CreatedAt:     d.CreatedAt,
	}
}

func (m *InvestmentMovement) ToDomain() *domain.InvestmentMovement {
	return &domain.InvestmentMovement{
		ID:            m.ID,
		AssetID:       m.AssetID,
		TransactionID: m.TransactionID,
		Kind:          domain.InvestmentMovementKind(m.Kind),
		Quantity:      m.Quantity,
		CreatedAt:     m.CreatedAt,
	}
}
