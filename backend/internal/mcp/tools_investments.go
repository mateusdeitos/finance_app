package mcp

import (
	"context"

	"github.com/finance_app/backend/internal/domain"
	pkgErrors "github.com/finance_app/backend/pkg/errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Investment tools. Writes reuse writeScope: every movement is backed by a
// regular transaction, so they carry the same financial effect as the
// transaction tools.

type investmentAssetInput struct {
	Name                string                     `json:"name"                  jsonschema:"Asset name, e.g. PETR4 or CDB Banco X 110% CDI"`
	AssetType           domain.InvestmentAssetType `json:"asset_type"            jsonschema:"Asset type: cdb, lci, lca, tesouro_direto, acao, fii, etf, bdr, fundo, debenture, cri_cra, poupanca, previdencia, cripto or outro"`
	Broker              *string                    `json:"broker,omitempty"      jsonschema:"Broker name (free text), e.g. XP Investimentos"`
	CurrentBalanceCents int64                      `json:"current_balance_cents" jsonschema:"Current balance of the asset, in cents"`
	Quantity            float64                    `json:"quantity,omitempty"    jsonschema:"Quantity held (shares, quotas…)"`
}

func (in investmentAssetInput) toDomain() domain.InvestmentAssetInput {
	return domain.InvestmentAssetInput{
		Name:           in.Name,
		AssetType:      in.AssetType,
		Broker:         in.Broker,
		CurrentBalance: in.CurrentBalanceCents,
		Quantity:       in.Quantity,
	}
}

func assetInputsToDomain(inputs []investmentAssetInput) []domain.InvestmentAssetInput {
	out := make([]domain.InvestmentAssetInput, len(inputs))
	for i, in := range inputs {
		out[i] = in.toDomain()
	}
	return out
}

// ---------------------------------------------------------------------------
// Read
// ---------------------------------------------------------------------------

type listInvestmentsInput struct {
	AccountID *int `json:"account_id,omitempty" jsonschema:"Only this investment account; omit for all"`
}

func (s *Server) listInvestments(ctx context.Context, _ *mcp.CallToolRequest, in listInvestmentsInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, readScope)
	if err != nil {
		return nil, nil, err
	}
	accounts, err := s.services.Account.Search(ctx, domain.AccountSearchOptions{UserIDs: []int{id}})
	if err != nil {
		return nil, nil, err
	}
	investmentAccounts := make([]*domain.Account, 0)
	for _, a := range accounts {
		if a.Type == domain.AccountTypeInvestment && (in.AccountID == nil || a.ID == *in.AccountID) {
			investmentAccounts = append(investmentAccounts, a)
		}
	}
	assets, err := s.services.Investment.ListAssets(ctx, id, in.AccountID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{
		"accounts": investmentAccounts,
		"assets":   assets,
	}, nil
}

type assetIDInput struct {
	AssetID int `json:"asset_id"`
}

func (s *Server) listInvestmentMovements(ctx context.Context, _ *mcp.CallToolRequest, in assetIDInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, readScope)
	if err != nil {
		return nil, nil, err
	}
	movements, err := s.services.Investment.ListMovements(ctx, id, in.AssetID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"movements": movements}, nil
}

// ---------------------------------------------------------------------------
// Accounts
// ---------------------------------------------------------------------------

type createInvestmentAccountInput struct {
	Name        string                 `json:"name"`
	Description *string                `json:"description,omitempty"`
	Assets      []investmentAssetInput `json:"assets"                jsonschema:"At least one asset; the account's initial balance is the sum of their balances"`
}

func (s *Server) createInvestmentAccount(ctx context.Context, _ *mcp.CallToolRequest, in createInvestmentAccountInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	account, err := s.services.Investment.CreateAccount(ctx, id, &domain.CreateInvestmentAccountRequest{
		Name:        in.Name,
		Description: in.Description,
		Assets:      assetInputsToDomain(in.Assets),
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"account": account}, nil
}

type convertToInvestmentAccountInput struct {
	AccountID     int                    `json:"account_id"`
	Assets        []investmentAssetInput `json:"assets"                   jsonschema:"At least one asset held in the account"`
	AdjustBalance bool                   `json:"adjust_balance,omitempty" jsonschema:"When true, the difference between the sum of the assets and the current account balance is registered today as appreciation (assets above the balance) or depreciation (below), split across the assets proportionally. When false the account balance is kept and the difference stays as cash."`
}

func (s *Server) convertToInvestmentAccount(ctx context.Context, _ *mcp.CallToolRequest, in convertToInvestmentAccountInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	account, err := s.services.Investment.ConvertAccount(ctx, id, in.AccountID, &domain.ConvertToInvestmentAccountRequest{
		Assets:        assetInputsToDomain(in.Assets),
		AdjustBalance: in.AdjustBalance,
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"account": account}, nil
}

// ---------------------------------------------------------------------------
// Assets
// ---------------------------------------------------------------------------

type createInvestmentAssetInput struct {
	AccountID           int                  `json:"account_id"                       jsonschema:"Investment account that holds the asset"`
	Asset               investmentAssetInput `json:"asset"`
	AddToAccountBalance bool                 `json:"add_to_account_balance,omitempty" jsonschema:"True when the asset's balance is new money not yet in the account balance; false when it was bought with money already in the account"`
}

func (s *Server) createInvestmentAsset(ctx context.Context, _ *mcp.CallToolRequest, in createInvestmentAssetInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	asset, err := s.services.Investment.CreateAsset(ctx, id, in.AccountID, in.Asset.toDomain(), in.AddToAccountBalance)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"asset": asset}, nil
}

type updateInvestmentAssetInput struct {
	AssetID             int                         `json:"asset_id"`
	Name                *string                     `json:"name,omitempty"`
	AssetType           *domain.InvestmentAssetType `json:"asset_type,omitempty"            jsonschema:"Asset type: cdb, lci, lca, tesouro_direto, acao, fii, etf, bdr, fundo, debenture, cri_cra, poupanca, previdencia, cripto or outro"`
	Broker              *string                     `json:"broker,omitempty"                jsonschema:"Broker name; empty string clears it"`
	InitialBalanceCents *int64                      `json:"initial_balance_cents,omitempty" jsonschema:"Position informed when the asset was registered, in cents (movements are added on top of it). Does not change the account balance."`
	InitialQuantity     *float64                    `json:"initial_quantity,omitempty"      jsonschema:"Quantity informed when the asset was registered"`
}

func (s *Server) updateInvestmentAsset(ctx context.Context, _ *mcp.CallToolRequest, in updateInvestmentAssetInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	current, err := s.findAsset(ctx, id, in.AssetID)
	if err != nil {
		return nil, nil, err
	}
	input := domain.InvestmentAssetInput{
		Name:           current.Name,
		AssetType:      current.AssetType,
		Broker:         current.Broker,
		CurrentBalance: current.InitialBalance,
		Quantity:       current.InitialQuantity,
	}
	if in.Name != nil {
		input.Name = *in.Name
	}
	if in.AssetType != nil {
		input.AssetType = *in.AssetType
	}
	if in.Broker != nil {
		input.Broker = in.Broker
	}
	if in.InitialBalanceCents != nil {
		input.CurrentBalance = *in.InitialBalanceCents
	}
	if in.InitialQuantity != nil {
		input.Quantity = *in.InitialQuantity
	}
	asset, err := s.services.Investment.UpdateAsset(ctx, id, in.AssetID, input)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"asset": asset}, nil
}

func (s *Server) deleteInvestmentAsset(ctx context.Context, _ *mcp.CallToolRequest, in assetIDInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	err = s.services.Investment.DeleteAsset(ctx, id, in.AssetID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"asset_id": in.AssetID, "deleted": true}, nil
}

// findAsset loads one of the user's assets; other users' assets read as not found.
func (s *Server) findAsset(ctx context.Context, userID, assetID int) (*domain.InvestmentAsset, error) {
	assets, err := s.services.Investment.ListAssets(ctx, userID, nil)
	if err != nil {
		return nil, err
	}
	for _, a := range assets {
		if a.ID == assetID {
			return a, nil
		}
	}
	return nil, pkgErrors.NotFound("investment asset")
}

// ---------------------------------------------------------------------------
// Movements
// ---------------------------------------------------------------------------

type createInvestmentMovementInput struct {
	AssetID     int                           `json:"asset_id"`
	Kind        domain.InvestmentMovementKind `json:"kind"                  jsonschema:"contribution (aporte: transfer from account_id into the investment account), withdrawal (resgate: transfer to account_id), appreciation (valorização: income), depreciation (desvalorização: expense) or dividend (dividendos: income)"`
	AmountCents int64                         `json:"amount_cents"`
	Date        string                        `json:"date"                  jsonschema:"Movement date in YYYY-MM-DD format"`
	Description string                        `json:"description,omitempty" jsonschema:"Optional; defaults to e.g. 'Aporte - <asset>'"`
	AccountID   *int                          `json:"account_id,omitempty"  jsonschema:"Required for contribution (origin account) and withdrawal (destination account)"`
	CategoryID  *int                          `json:"category_id,omitempty" jsonschema:"Optional for appreciation, depreciation and dividend; defaults to the 'Investimentos' category"`
	Quantity    *float64                      `json:"quantity,omitempty"    jsonschema:"Optional quantity bought (contribution) or sold (withdrawal)"`
}

func (s *Server) createInvestmentMovement(ctx context.Context, _ *mcp.CallToolRequest, in createInvestmentMovementInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	date, err := parseMCPDate(in.Date)
	if err != nil {
		return nil, nil, err
	}
	movement, err := s.services.Investment.CreateMovement(ctx, id, in.AssetID, &domain.CreateInvestmentMovementRequest{
		Kind:        in.Kind,
		Amount:      in.AmountCents,
		Date:        date,
		Description: in.Description,
		AccountID:   in.AccountID,
		CategoryID:  in.CategoryID,
		Quantity:    in.Quantity,
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"movement": movement}, nil
}

type movementIDInput struct {
	MovementID int `json:"movement_id"`
}

func (s *Server) deleteInvestmentMovement(ctx context.Context, _ *mcp.CallToolRequest, in movementIDInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	err = s.services.Investment.DeleteMovement(ctx, id, in.MovementID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"movement_id": in.MovementID, "deleted": true}, nil
}

// ---------------------------------------------------------------------------
// Linking existing transfers
// ---------------------------------------------------------------------------

func (s *Server) listLinkableInvestmentTransfers(ctx context.Context, _ *mcp.CallToolRequest, in assetIDInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, readScope)
	if err != nil {
		return nil, nil, err
	}
	transfers, err := s.services.InvestmentLink.ListLinkableTransfers(ctx, id, in.AssetID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"transfers": transfers}, nil
}

type linkInvestmentTransfersInput struct {
	AssetID         int   `json:"asset_id"`
	TransactionIDs  []int `json:"transaction_ids"             jsonschema:"transaction_id values returned by finance_list_linkable_investment_transfers"`
	RemainingIsGain bool  `json:"remaining_is_gain,omitempty" jsonschema:"Only matters when a transfer made on or before the asset registration is linked: true treats what is left of the initial balance as return earned before the registration; false keeps it as invested principal"`
}

func (s *Server) linkInvestmentTransfers(ctx context.Context, _ *mcp.CallToolRequest, in linkInvestmentTransfersInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	asset, err := s.services.InvestmentLink.LinkTransfers(ctx, id, in.AssetID, &domain.LinkInvestmentTransfersRequest{
		TransactionIDs:  in.TransactionIDs,
		RemainingIsGain: in.RemainingIsGain,
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"asset": asset}, nil
}

func (s *Server) unlinkInvestmentMovement(ctx context.Context, _ *mcp.CallToolRequest, in movementIDInput) (*mcp.CallToolResult, map[string]any, error) {
	id, err := userID(ctx, writeScope)
	if err != nil {
		return nil, nil, err
	}
	err = s.services.InvestmentLink.UnlinkMovement(ctx, id, in.MovementID)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"movement_id": in.MovementID, "unlinked": true}, nil
}
