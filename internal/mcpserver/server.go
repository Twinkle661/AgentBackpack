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
	}, i.itemPatch)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "inventory_drop",
		Description: "Drop an item from the inventory.",
	}, i.itemDrop)

	// Wallet
	// Lists
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_list",
		Description: "List all wallet currencies.",
	}, w.listAll)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_list_currency",
		Description: "List the balance of a currency.",
	}, w.listCurrency)

	// Acts
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_set",
		Description: "Set a currency balance. Use force to overwrite an existing balance.",
	}, w.setCurrency)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_add",
		Description: "Add a positive delta to an existing currency balance.",
	}, w.addCurrency)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "wallet_deduct",
		Description: "Deduct a positive delta from an existing currency balance.",
	}, w.deductCurrency)

	return server
}
