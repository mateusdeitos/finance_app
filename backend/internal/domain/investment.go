package domain

import "time"

// InvestmentAssetType classifies an asset (ativo) held by an investment account.
type InvestmentAssetType string

const (
	InvestmentAssetTypeCDB       InvestmentAssetType = "cdb"
	InvestmentAssetTypeLCI       InvestmentAssetType = "lci"
	InvestmentAssetTypeLCA       InvestmentAssetType = "lca"
	InvestmentAssetTypeTesouro   InvestmentAssetType = "tesouro_direto"
	InvestmentAssetTypeStock     InvestmentAssetType = "acao"
	InvestmentAssetTypeFII       InvestmentAssetType = "fii"
	InvestmentAssetTypeETF       InvestmentAssetType = "etf"
	InvestmentAssetTypeBDR       InvestmentAssetType = "bdr"
	InvestmentAssetTypeFund      InvestmentAssetType = "fundo"
	InvestmentAssetTypeDebenture InvestmentAssetType = "debenture"
	InvestmentAssetTypeCRICRA    InvestmentAssetType = "cri_cra"
	InvestmentAssetTypeSavings   InvestmentAssetType = "poupanca"
	InvestmentAssetTypePension   InvestmentAssetType = "previdencia"
	InvestmentAssetTypeCrypto    InvestmentAssetType = "cripto"
	InvestmentAssetTypeOther     InvestmentAssetType = "outro"
)

var validInvestmentAssetTypes = map[InvestmentAssetType]struct{}{
	InvestmentAssetTypeCDB:       {},
	InvestmentAssetTypeLCI:       {},
	InvestmentAssetTypeLCA:       {},
	InvestmentAssetTypeTesouro:   {},
	InvestmentAssetTypeStock:     {},
	InvestmentAssetTypeFII:       {},
	InvestmentAssetTypeETF:       {},
	InvestmentAssetTypeBDR:       {},
	InvestmentAssetTypeFund:      {},
	InvestmentAssetTypeDebenture: {},
	InvestmentAssetTypeCRICRA:    {},
	InvestmentAssetTypeSavings:   {},
	InvestmentAssetTypePension:   {},
	InvestmentAssetTypeCrypto:    {},
	InvestmentAssetTypeOther:     {},
}

func (t InvestmentAssetType) IsValid() bool {
	_, ok := validInvestmentAssetTypes[t]
	return ok
}

// InvestmentMovementKind classifies a transaction registered against an asset.
//
//   - contribution (aporte): transfer from a source account into the
//     investment account; increases the asset position.
//   - withdrawal (resgate): transfer from the investment account to a
//     destination account; decreases the asset position.
//   - appreciation (valorização): income on the investment account; increases
//     the asset position.
//   - depreciation (desvalorização): expense on the investment account;
//     decreases the asset position.
//   - dividend (dividendos/proventos): income on the investment account. It is
//     cash paid out by the asset, so it does NOT change the asset position —
//     it shows up as uninvested balance on the account.
type InvestmentMovementKind string

const (
	InvestmentMovementKindContribution InvestmentMovementKind = "contribution"
	InvestmentMovementKindWithdrawal   InvestmentMovementKind = "withdrawal"
	InvestmentMovementKindAppreciation InvestmentMovementKind = "appreciation"
	InvestmentMovementKindDepreciation InvestmentMovementKind = "depreciation"
	InvestmentMovementKindDividend     InvestmentMovementKind = "dividend"
)

func (k InvestmentMovementKind) IsValid() bool {
	switch k {
	case InvestmentMovementKindContribution,
		InvestmentMovementKindWithdrawal,
		InvestmentMovementKindAppreciation,
		InvestmentMovementKindDepreciation,
		InvestmentMovementKindDividend:
		return true
	}
	return false
}

// TransactionType returns the transaction type backing a movement of this kind.
func (k InvestmentMovementKind) TransactionType() TransactionType {
	switch k {
	case InvestmentMovementKindContribution, InvestmentMovementKindWithdrawal:
		return TransactionTypeTransfer
	case InvestmentMovementKindDepreciation:
		return TransactionTypeExpense
	case InvestmentMovementKindAppreciation, InvestmentMovementKindDividend:
		return TransactionTypeIncome
	default:
		return TransactionTypeIncome
	}
}

// IsTransfer reports whether the movement moves money between accounts.
func (k InvestmentMovementKind) IsTransfer() bool {
	return k.TransactionType() == TransactionTypeTransfer
}

// AcceptsQuantity reports whether the movement can change the asset quantity
// (buying or selling units).
func (k InvestmentMovementKind) AcceptsQuantity() bool {
	return k.IsTransfer()
}

type InvestmentAsset struct {
	ID             int                 `json:"id"`
	UserID         int                 `json:"user_id"`
	AccountID      int                 `json:"account_id"`
	Name           string              `json:"name"`
	AssetType      InvestmentAssetType `json:"asset_type"`
	Broker         *string             `json:"broker,omitempty"`
	InitialBalance int64               `json:"initial_balance"` // cents
	// InitialInvested is the invested principal (cost) within InitialBalance;
	// the rest is return earned before the asset was registered. Cents.
	InitialInvested int64      `json:"initial_invested"`
	InitialQuantity float64    `json:"initial_quantity"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
	// Summary is computed from InitialBalance/InitialQuantity plus the asset's
	// (non-deleted) movements. Read-only.
	Summary *InvestmentAssetSummary `json:"summary,omitempty"`
}

// InvestmentAssetSummary aggregates an asset's movements. All amounts in cents.
type InvestmentAssetSummary struct {
	// CurrentBalance = initial_balance + contributions + appreciation
	//                  - withdrawals - depreciation
	CurrentBalance int64 `json:"current_balance"`
	// Quantity = initial_quantity + quantity bought - quantity sold
	Quantity float64 `json:"quantity"`
	// Invested = initial_invested + contributions - withdrawals (principal)
	Invested      int64 `json:"invested"`
	Contributions int64 `json:"contributions"`
	Withdrawals   int64 `json:"withdrawals"`
	Appreciation  int64 `json:"appreciation"`
	Depreciation  int64 `json:"depreciation"`
	Dividends     int64 `json:"dividends"`
}

type InvestmentAssetSearchOptions struct {
	IDs        []int
	UserIDs    []int
	AccountIDs []int
}

// InvestmentAssetInput is the payload used to register (or edit) an asset.
type InvestmentAssetInput struct {
	Name           string              `json:"name"`
	AssetType      InvestmentAssetType `json:"asset_type"`
	Broker         *string             `json:"broker,omitempty"`
	CurrentBalance int64               `json:"current_balance"` // saldo atual, cents
	Quantity       float64             `json:"quantity"`
}

// CreateInvestmentAccountRequest creates a new account of type investment
// along with its assets. The account's initial balance is the sum of the
// assets' current balances.
type CreateInvestmentAccountRequest struct {
	Name                  string                 `json:"name"`
	Description           *string                `json:"description,omitempty"`
	AvatarBackgroundColor *string                `json:"avatar_background_color,omitempty"`
	Assets                []InvestmentAssetInput `json:"assets"`
}

// ConvertToInvestmentAccountRequest turns an existing regular account into an
// investment account. By default the account balance is preserved and the
// informed assets describe how that balance is allocated. With AdjustBalance
// the difference between the sum of the assets and the current account
// balance is registered as appreciation (assets above the balance) or
// depreciation (assets below it), so both end up matching.
type ConvertToInvestmentAccountRequest struct {
	Assets        []InvestmentAssetInput `json:"assets"`
	AdjustBalance bool                   `json:"adjust_balance"`
}

type InvestmentMovement struct {
	ID            int                    `json:"id"`
	AssetID       int                    `json:"asset_id"`
	TransactionID int                    `json:"transaction_id"`
	Kind          InvestmentMovementKind `json:"kind"`
	Quantity      *float64               `json:"quantity,omitempty"`
	CreatedAt     *time.Time             `json:"created_at"`
	// Fields below are read from the backing transaction.
	Amount      int64     `json:"amount"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	// CounterpartAccountID is the other account of a contribution/withdrawal
	// (source for contributions, destination for withdrawals).
	CounterpartAccountID *int `json:"counterpart_account_id,omitempty"`
}

// CreateInvestmentMovementRequest registers a movement against an asset. It
// creates a regular transaction on the investment account:
//   - contribution: transfer from AccountID (origem) into the investment account
//   - withdrawal: transfer from the investment account to AccountID (destino)
//   - appreciation/dividend: income; depreciation: expense
//
// CategoryID is optional for income/expense kinds: when omitted, the user's
// root "Investimentos" category is used (created on demand).
type CreateInvestmentMovementRequest struct {
	Kind        InvestmentMovementKind `json:"kind"`
	Amount      int64                  `json:"amount"`
	Date        Date                   `json:"date"`
	Description string                 `json:"description"`
	AccountID   *int                   `json:"account_id,omitempty"`
	CategoryID  *int                   `json:"category_id,omitempty"`
	Quantity    *float64               `json:"quantity,omitempty"`
}

type InvestmentMovementSearchOptions struct {
	IDs      []int
	AssetIDs []int
}

// LinkableTransfer is an existing transfer into (contribution) or out of
// (withdrawal) an investment account that is not linked to any asset yet.
// TransactionID is the transfer's debit leg, the one a movement points to.
type LinkableTransfer struct {
	TransactionID        int                    `json:"transaction_id"`
	Kind                 InvestmentMovementKind `json:"kind"`
	Amount               int64                  `json:"amount"`
	Date                 time.Time              `json:"date"`
	Description          string                 `json:"description"`
	CounterpartAccountID *int                   `json:"counterpart_account_id,omitempty"`
	// BeforeRegistration is true when the transfer is dated on or before the
	// day the asset was registered: its money is already part of the balance
	// informed then, so linking it moves that amount out of the initial
	// balance instead of adding to the position.
	BeforeRegistration bool `json:"before_registration"`
}

// LinkInvestmentTransfersRequest links existing transfers to an asset as
// contributions/withdrawals.
type LinkInvestmentTransfersRequest struct {
	TransactionIDs []int `json:"transaction_ids"`
	// RemainingIsGain classifies what is left of the initial balance after
	// linking transfers made before the registration: true treats it as
	// return earned before the registration (invested principal becomes the
	// linked transfers only); false keeps it as invested principal.
	RemainingIsGain bool `json:"remaining_is_gain"`
}
