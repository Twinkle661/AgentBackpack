package mcpserver

import (
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MCPInventory struct {
	inventory inventory.Inventory
}

type MCPWallet struct {
	wallet wallet.Wallet
}

func New(
	strInventory inventory.Inventory,
	strWallet wallet.Wallet,
) *mcp.Server {
	i := &MCPInventory{
		inventory: strInventory,
	}
	w := &MCPWallet{
		wallet: strWallet,
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "AgentBackpack",
		Version: "0.1.0",
	}, nil)

	// Inventory
	// Lists
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_list",
		Description: "List all inventory items.",
	}, i.listAll)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_list_hotbar",
		Description: "List inventory items in the hotbar.",
	}, i.listHotbar)

	// Acts
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_put",
		Description: "Put a new item in the inventory.",
	}, i.itemPut)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_patch",
		Description: "Patch an inventory item. Fields: item, in_hotbar, quantity, description.",
		// Inference turns Value's Go any type into the boolean schema true,
		// which some MCP clients cannot decode. Publish an explicit object schema.
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"item":  map[string]any{"type": "string"},
				"field": map[string]any{"type": "string", "enum": []string{"item", "in_hotbar", "quantity", "description"}},
				"value": map[string]any{"anyOf": []map[string]any{
					{"type": "string"}, {"type": "boolean"}, {"type": "integer"},
				}},
				"note": map[string]any{"type": "string"},
			},
			"required": []string{"item", "field", "value", "note"},
		},
	}, i.itemPatch)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_drop",
		Description: "Drop an item from the inventory.",
	}, i.itemDrop)

	// Wallet
	// Lists
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_list",
		Description: "List all wallet currencies and balances. Amount values are formatted numeric strings in major currency units.",
	}, w.listAll)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_list_currency",
		Description: "List the balance of a currency. Amount is a formatted numeric string in major currency units.",
	}, w.listCurrency)

	// Acts
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_set",
		Description: "Set a nonzero currency balance using a string amount, e.g. currency GBP with amount \"12.30\", or JPY with amount \"1230\". A nonempty note is required. Use force to overwrite an existing balance.",
	}, w.setCurrency)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_add",
		Description: "Add a positive string delta to an existing currency balance, e.g. currency GBP with delta \"1.00\" adds one pound. Use wallet_set first if the currency does not exist.",
	}, w.addCurrency)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_deduct",
		Description: "Deduct a positive string delta from an existing currency balance, e.g. currency GBP with delta \"1.00\" deducts one pound. Pass a positive delta, not a negative number. Use wallet_set first if the currency does not exist.",
	}, w.deductCurrency)

	return server
}
