package mcp

import (
	"context"
	"errors"
	"strconv"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// protocolServer registers the complete MCP tool surface for one request.
func (s *Server) protocolServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "dividim",
		Version: "1.0.0",
	}, nil)
	read := &mcp.ToolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: boolPtr(false),
		OpenWorldHint:   boolPtr(false),
	}
	write := &mcp.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: boolPtr(false),
		OpenWorldHint:   boolPtr(false),
	}
	destructive := &mcp.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: boolPtr(true),
		OpenWorldHint:   boolPtr(false),
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_get_context",
		Description: "Lista contas, categorias, tags e conexões disponíveis ao usuário.",
		Annotations: read,
	}, s.getContext)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_list_transactions",
		Description: "Lista transações do mês; valores são sempre centavos.",
		Annotations: read,
	}, s.listTransactions)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_get_transaction",
		Description: "Obtém uma transação pertencente ao usuário autenticado.",
		Annotations: read,
	}, s.getTransaction)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_get_balance",
		Description: "Calcula o saldo do período em centavos.",
		Annotations: read,
	}, s.getBalance)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_suggest_transactions",
		Description: "Sugere lançamentos anteriores a partir de uma descrição.",
		Annotations: read,
	}, s.suggestTransactions)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_create_transaction",
		Description: "Cria uma despesa, receita ou transferência. Requer aprovação do cliente MCP.",
		Annotations: write,
	}, s.createTransaction)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_update_transaction",
		Description: "Atualiza uma transação. propagation_settings é obrigatório.",
		Annotations: destructive,
	}, s.updateTransaction)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_delete_transaction",
		Description: "Exclui uma transação. propagation_settings é obrigatório.",
		Annotations: destructive,
	}, s.deleteTransaction)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_list_investments",
		Description: "Lista contas de investimento e seus ativos com posição atual, aportes, resgates, valorização, desvalorização e dividendos (centavos).",
		Annotations: read,
	}, s.listInvestments)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_list_investment_movements",
		Description: "Lista o histórico de movimentações de um ativo.",
		Annotations: read,
	}, s.listInvestmentMovements)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_create_investment_account",
		Description: "Cria uma conta de investimento com seus ativos; o saldo inicial é a soma dos ativos.",
		Annotations: write,
	}, s.createInvestmentAccount)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_convert_to_investment_account",
		Description: "Converte uma conta existente em conta de investimento informando os ativos; opcionalmente lança a diferença de saldo como valorização/desvalorização.",
		Annotations: destructive,
	}, s.convertToInvestmentAccount)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_create_investment_asset",
		Description: "Adiciona um ativo a uma conta de investimento.",
		Annotations: write,
	}, s.createInvestmentAsset)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_update_investment_asset",
		Description: "Atualiza os dados cadastrais de um ativo; não cria transações nem altera o saldo da conta.",
		Annotations: destructive,
	}, s.updateInvestmentAsset)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_delete_investment_asset",
		Description: "Exclui um ativo; as transações já lançadas são mantidas.",
		Annotations: destructive,
	}, s.deleteInvestmentAsset)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_create_investment_movement",
		Description: "Registra aporte, resgate, valorização, desvalorização ou dividendos de um ativo, gerando a transação vinculada.",
		Annotations: write,
	}, s.createInvestmentMovement)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_delete_investment_movement",
		Description: "Exclui uma movimentação de investimento e a transação vinculada.",
		Annotations: destructive,
	}, s.deleteInvestmentMovement)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_list_linkable_investment_transfers",
		Description: "Lista transferências já existentes de/para a conta de um ativo que ainda não estão vinculadas a nenhum ativo (possíveis aportes ou resgates).",
		Annotations: read,
	}, s.listLinkableInvestmentTransfers)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_link_investment_transfers",
		Description: "Vincula transferências existentes a um ativo como aportes/resgates, sem criar transações.",
		Annotations: write,
	}, s.linkInvestmentTransfers)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "finance_unlink_investment_movement",
		Description: "Desvincula um aporte/resgate do ativo; a transferência é mantida.",
		Annotations: destructive,
	}, s.unlinkInvestmentMovement)

	return server
}

func userID(ctx context.Context, scope string) (int, error) {
	ti := mcpauth.TokenInfoFromContext(ctx)
	if ti == nil || !contains(ti.Scopes, scope) {
		return 0, errors.New("insufficient scope")
	}
	id, err := strconv.Atoi(ti.UserID)
	return id, err
}

type empty struct{}
