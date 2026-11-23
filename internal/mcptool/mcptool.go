// Package mcptool exposes the inventory and wallet as MCP tools.
//
// Tool inputs and outputs use the same snake_case JSON shapes as the REST
// API. Results are always JSON objects so they are valid structured
// content. Domain errors are returned as tool errors with their message;
// internal errors are logged and reported as "internal error".
package mcptool

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Options struct {
	Version string
	// Debug registers the admin_reset tool.
	Debug bool
}

type tools struct {
	inv *inventory.Inventory
	wal *wallet.Wallet
}

const amountRules = "Major units as a plain decimal string: at most 2 decimal places by default, 3 for KWD/BHD/OMR etc., none for JPY/KRW etc. " +
	`Missing places are filled with zeros, so GBP "5" means 5.00. No currency symbols, commas or exponents.`

func New(inv *inventory.Inventory, wal *wallet.Wallet, opts Options) *mcp.Server {
	t := &tools{inv: inv, wal: wal}
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "AgentBackpack", Version: version}, nil)

	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	// Inventory
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_list",
		Description: "List every item in the inventory.",
		Annotations: readOnly,
	}, t.inventoryList)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_hotbar",
		Description: "List the items in the hotbar and the number of hotbar slots.",
		Annotations: readOnly,
	}, t.inventoryHotbar)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_get",
		Description: "Get one inventory item by name.",
		Annotations: readOnly,
	}, t.inventoryGet)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_put",
		Description: "Add a new item. Fails if the item already exists (use inventory_update) or if putting it in the hotbar would exceed the hotbar slots.",
	}, t.inventoryPut)
	mcp.AddTool(s, &mcp.Tool{
		Name: "inventory_update",
		Description: "Change one or more fields of an existing item; omitted fields stay the same. " +
			"Setting quantity to 0 removes the item. Moving an item into a full hotbar fails. The name cannot be changed.",
		// Pointer fields would infer as ["null", T] types, which some clients
		// reject, so publish an explicit schema.
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":        map[string]any{"type": "string", "description": "Name of the item to update."},
				"in_hotbar":   map[string]any{"type": "boolean", "description": "Put the item in (true) or take it out of (false) the hotbar."},
				"quantity":    map[string]any{"type": "integer", "minimum": 0, "description": "New quantity; 0 removes the item."},
				"description": map[string]any{"type": "string", "description": "New nonempty description."},
				"note":        map[string]any{"type": "string", "description": "Required reason for the change."},
			},
			"required":             []string{"name", "note"},
			"additionalProperties": false,
		},
	}, t.inventoryUpdate)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_drop",
		Description: "Remove an item from the inventory entirely.",
	}, t.inventoryDrop)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "inventory_logs",
		Description: "Show recent inventory changes, newest first.",
		Annotations: readOnly,
	}, t.inventoryLogs)

	// Wallet
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallet_list",
		Description: "List every currency balance. Amounts are strings in major units.",
		Annotations: readOnly,
	}, t.walletList)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallet_get",
		Description: "Get the balance of one currency. Amount is a string in major units.",
		Annotations: readOnly,
	}, t.walletGet)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallet_set",
		Description: "Create a currency balance, or overwrite an existing one with force. Balances may be negative but not zero. " + amountRules,
	}, t.walletSet)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallet_add",
		Description: "Add a positive delta to an existing balance. Use wallet_set first if the currency has no balance. " + amountRules,
	}, t.walletAdd)
	mcp.AddTool(s, &mcp.Tool{
		Name: "wallet_deduct",
		Description: "Deduct a positive delta from an existing balance (pass a positive number). The balance may go negative; " +
			"a balance that reaches exactly 0 is removed. " + amountRules,
	}, t.walletDeduct)
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallet_logs",
		Description: "Show recent wallet changes, newest first. Deltas are signed changes in major units.",
		Annotations: readOnly,
	}, t.walletLogs)

	if opts.Debug {
		mcp.AddTool(s, &mcp.Tool{
			Name:        "admin_reset",
			Description: "DEBUG ONLY: delete all inventory items or all wallet balances. The change log is kept.",
		}, t.adminReset)
	}
	return s
}

// ---- shared types ----

type noInput struct{}

type itemsOut struct {
	Items []inventory.Item `json:"items"`
}

type hotbarOut struct {
	Items []inventory.Item `json:"items"`
	Slots int              `json:"slots"`
}

type itemOut struct {
	Item    inventory.Item `json:"item"`
	Removed bool           `json:"removed"`
}

type balancesOut struct {
	Balances []wallet.Balance `json:"balances"`
}

type balanceOut struct {
	Balance wallet.Balance `json:"balance"`
	Removed bool           `json:"removed"`
}

type okOut struct {
	OK bool `json:"ok"`
}

type logsIn struct {
	Limit int `json:"limit,omitempty" jsonschema:"Number of entries, default 50, max 500."`
}

// toolErr converts an error for the client, hiding internal details.
func toolErr(tool string, err error) error {
	if apperr.KindOf(err) == apperr.Internal {
		slog.Error("tool failed", "tool", tool, "error", err)
		return errors.New("internal error")
	}
	slog.Debug("tool rejected", "tool", tool, "error", err)
	return err
}

// ---- inventory ----

type nameIn struct {
	Name string `json:"name" jsonschema:"Item name."`
}

type putIn struct {
	Name        string `json:"name" jsonschema:"Unique item name."`
	InHotbar    bool   `json:"in_hotbar,omitempty" jsonschema:"Put the item in the hotbar; defaults to false."`
	Quantity    int64  `json:"quantity" jsonschema:"Quantity, at least 1."`
	Description string `json:"description" jsonschema:"Nonempty description of the item."`
	Note        string `json:"note" jsonschema:"Required reason for the change."`
}

type updateIn struct {
	Name        string  `json:"name"`
	InHotbar    *bool   `json:"in_hotbar,omitempty"`
	Quantity    *int64  `json:"quantity,omitempty"`
	Description *string `json:"description,omitempty"`
	Note        string  `json:"note"`
}

type dropIn struct {
	Name string `json:"name" jsonschema:"Item name."`
	Note string `json:"note" jsonschema:"Required reason for the change."`
}

type inventoryLogsOut struct {
	Logs []inventory.LogEntry `json:"logs"`
}

func (t *tools) inventoryList(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, itemsOut, error) {
	items, err := t.inv.List(ctx)
	if err != nil {
		return nil, itemsOut{}, toolErr("inventory_list", err)
	}
	return nil, itemsOut{Items: items}, nil
}

func (t *tools) inventoryHotbar(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, hotbarOut, error) {
	items, err := t.inv.Hotbar(ctx)
	if err != nil {
		return nil, hotbarOut{}, toolErr("inventory_hotbar", err)
	}
	return nil, hotbarOut{Items: items, Slots: t.inv.HotbarSlots()}, nil
}

func (t *tools) inventoryGet(ctx context.Context, _ *mcp.CallToolRequest, in nameIn) (*mcp.CallToolResult, itemOut, error) {
	it, err := t.inv.Get(ctx, in.Name)
	if err != nil {
		return nil, itemOut{}, toolErr("inventory_get", err)
	}
	return nil, itemOut{Item: it}, nil
}

func (t *tools) inventoryPut(ctx context.Context, _ *mcp.CallToolRequest, in putIn) (*mcp.CallToolResult, itemOut, error) {
	it, err := t.inv.Put(ctx, inventory.Item{
		Name:        in.Name,
		InHotbar:    in.InHotbar,
		Quantity:    in.Quantity,
		Description: in.Description,
	}, in.Note)
	if err != nil {
		return nil, itemOut{}, toolErr("inventory_put", err)
	}
	return nil, itemOut{Item: it}, nil
}

func (t *tools) inventoryUpdate(ctx context.Context, _ *mcp.CallToolRequest, in updateIn) (*mcp.CallToolResult, itemOut, error) {
	it, err := t.inv.Update(ctx, in.Name, inventory.Patch{
		InHotbar:    in.InHotbar,
		Quantity:    in.Quantity,
		Description: in.Description,
	}, in.Note)
	if err != nil {
		return nil, itemOut{}, toolErr("inventory_update", err)
	}
	return nil, itemOut{Item: it, Removed: it.Quantity == 0}, nil
}

func (t *tools) inventoryDrop(ctx context.Context, _ *mcp.CallToolRequest, in dropIn) (*mcp.CallToolResult, okOut, error) {
	if err := t.inv.Drop(ctx, in.Name, in.Note); err != nil {
		return nil, okOut{}, toolErr("inventory_drop", err)
	}
	return nil, okOut{OK: true}, nil
}

func (t *tools) inventoryLogs(ctx context.Context, _ *mcp.CallToolRequest, in logsIn) (*mcp.CallToolResult, inventoryLogsOut, error) {
	logs, err := t.inv.Logs(ctx, in.Limit)
	if err != nil {
		return nil, inventoryLogsOut{}, toolErr("inventory_logs", err)
	}
	return nil, inventoryLogsOut{Logs: logs}, nil
}

// ---- wallet ----

type currencyIn struct {
	Currency string `json:"currency" jsonschema:"Three-letter ISO 4217 currency code, e.g. GBP, JPY, KWD (case-insensitive)."`
}

type setIn struct {
	Currency string `json:"currency" jsonschema:"Three-letter ISO 4217 currency code, e.g. GBP, JPY, KWD (case-insensitive)."`
	Amount   string `json:"amount" jsonschema:"Nonzero balance in major units, e.g. \"12.30\" for GBP or \"1230\" for JPY. May be negative."`
	Note     string `json:"note" jsonschema:"Required reason for the change."`
	Force    bool   `json:"force,omitempty" jsonschema:"Overwrite an existing balance; defaults to false."`
}

type changeIn struct {
	Currency string `json:"currency" jsonschema:"Three-letter ISO 4217 currency code, e.g. GBP, JPY, KWD (case-insensitive)."`
	Delta    string `json:"delta" jsonschema:"Positive change in major units, e.g. \"1.50\" for GBP or \"150\" for JPY."`
	Note     string `json:"note" jsonschema:"Required reason for the change."`
}

type walletLogsOut struct {
	Logs []wallet.LogEntry `json:"logs"`
}

func (t *tools) walletList(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, balancesOut, error) {
	bs, err := t.wal.List(ctx)
	if err != nil {
		return nil, balancesOut{}, toolErr("wallet_list", err)
	}
	return nil, balancesOut{Balances: bs}, nil
}

func (t *tools) walletGet(ctx context.Context, _ *mcp.CallToolRequest, in currencyIn) (*mcp.CallToolResult, balanceOut, error) {
	b, err := t.wal.Get(ctx, in.Currency)
	if err != nil {
		return nil, balanceOut{}, toolErr("wallet_get", err)
	}
	return nil, balanceOut{Balance: b}, nil
}

func (t *tools) walletSet(ctx context.Context, _ *mcp.CallToolRequest, in setIn) (*mcp.CallToolResult, balanceOut, error) {
	b, err := t.wal.Set(ctx, in.Currency, in.Amount, in.Note, in.Force)
	if err != nil {
		return nil, balanceOut{}, toolErr("wallet_set", err)
	}
	return nil, balanceOut{Balance: b}, nil
}

func (t *tools) walletAdd(ctx context.Context, _ *mcp.CallToolRequest, in changeIn) (*mcp.CallToolResult, balanceOut, error) {
	b, err := t.wal.Add(ctx, in.Currency, in.Delta, in.Note)
	if err != nil {
		return nil, balanceOut{}, toolErr("wallet_add", err)
	}
	return nil, balanceOut{Balance: b, Removed: b.Zero()}, nil
}

func (t *tools) walletDeduct(ctx context.Context, _ *mcp.CallToolRequest, in changeIn) (*mcp.CallToolResult, balanceOut, error) {
	b, err := t.wal.Deduct(ctx, in.Currency, in.Delta, in.Note)
	if err != nil {
		return nil, balanceOut{}, toolErr("wallet_deduct", err)
	}
	return nil, balanceOut{Balance: b, Removed: b.Zero()}, nil
}

func (t *tools) walletLogs(ctx context.Context, _ *mcp.CallToolRequest, in logsIn) (*mcp.CallToolResult, walletLogsOut, error) {
	logs, err := t.wal.Logs(ctx, in.Limit)
	if err != nil {
		return nil, walletLogsOut{}, toolErr("wallet_logs", err)
	}
	return nil, walletLogsOut{Logs: logs}, nil
}

// ---- admin (debug only) ----

type resetIn struct {
	Target string `json:"target" jsonschema:"What to reset: inventory or wallet."`
	Note   string `json:"note" jsonschema:"Required reason for the reset."`
}

func (t *tools) adminReset(ctx context.Context, _ *mcp.CallToolRequest, in resetIn) (*mcp.CallToolResult, okOut, error) {
	var err error
	switch in.Target {
	case "inventory":
		err = t.inv.Reset(ctx, in.Note)
	case "wallet":
		err = t.wal.Reset(ctx, in.Note)
	default:
		err = apperr.Invalidf(`target must be "inventory" or "wallet"`)
	}
	if err != nil {
		return nil, okOut{}, toolErr("admin_reset", err)
	}
	return nil, okOut{OK: true}, nil
}
