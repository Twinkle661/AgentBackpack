package mcpserver

import (
	"context"
	"log/slog"

	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Lists
type MCPCurrencyList struct {
	Currency string `json:"currency"`
}

// Acts
// Set
type MCPCurrencySet struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
	Note     string `json:"note"`
	Force    bool   `json:"force,omitempty"`
}

// Add / Deduct
type MCPCurrencyAlt struct {
	Currency string `json:"currency"`
	Delta    int64  `json:"delta"`
	Note     string `json:"note,omitempty"`
}

func (wal *MCPWallet) listAll(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, any, error) {
	result, err := wal.wallet.List()
	if err != nil {
		slog.Warn("Wallet listAll failed", "error", err)
		return nil, nil, err
	}

	return nil, result, nil
}

func (wal *MCPWallet) listCurrency(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPCurrencyList,
) (*mcp.CallToolResult, any, error) {
	result, err := wal.wallet.ListCurrency(input.Currency)
	if err != nil {
		slog.Warn("Wallet listCurrency failed", "error", err)
		return nil, nil, err
	}

	return nil, result, nil
}

func (wal *MCPWallet) setCurrency(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPCurrencySet,
) (*mcp.CallToolResult, any, error) {
	err := wal.wallet.Set(wallet.WalletEntry{
		Currency: input.Currency,
		Amount:   input.Amount,
	}, input.Note, input.Force)
	if err != nil {
		slog.Warn("Wallet setCurrency failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}

func (wal *MCPWallet) addCurrency(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPCurrencyAlt,
) (*mcp.CallToolResult, any, error) {
	err := wal.wallet.Add(input.Currency, input.Delta, input.Note)
	if err != nil {
		slog.Warn("Wallet addCurrency failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}

func (wal *MCPWallet) deductCurrency(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPCurrencyAlt,
) (*mcp.CallToolResult, any, error) {
	err := wal.wallet.Deduct(input.Currency, input.Delta, input.Note)
	if err != nil {
		slog.Warn("Wallet deductCurrency failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}
