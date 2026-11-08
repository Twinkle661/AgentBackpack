package mcpserver

import (
	"context"
	"log/slog"

	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Lists
type MCPCurrencyList struct {
	Currency string `json:"currency" jsonschema:"Uppercase three-letter currency code, e.g. GBP, JPY, KWD."`
}

// Acts
// Set
type MCPCurrencySet struct {
	Currency string `json:"currency" jsonschema:"Uppercase three-letter currency code, e.g. GBP, JPY, KWD."`
	Amount   string `json:"amount" jsonschema:"Nonzero balance as a numeric string. Decimal strings use major units with exactly 2 decimal places by default, 3 for KWD, and no decimal point for JPY. Integer strings use minor units: GBP 1230 means 12.30 GBP. No currency symbols, commas, or exponent notation."`
	Note     string `json:"note" jsonschema:"Required nonempty reason for setting the balance."`
	Force    bool   `json:"force,omitempty" jsonschema:"Set true to overwrite an existing currency balance; defaults to false."`
}

// Add / Deduct
type MCPCurrencyAlt struct {
	Currency string `json:"currency" jsonschema:"Uppercase three-letter currency code, e.g. GBP, JPY, KWD."`
	Delta    string `json:"delta" jsonschema:"Positive change as a numeric string. Decimal strings use major units with exactly 2 decimal places by default, 3 for KWD, and no decimal point for JPY. Integer strings use minor units: GBP 1230 means 12.30 GBP. For deductions also pass a positive value. No currency symbols, commas, or exponent notation."`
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
