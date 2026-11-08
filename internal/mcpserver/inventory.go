package mcpserver

import (
	"context"
	"log/slog"

	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Acts
// Put
type MCPItemPut struct {
	Item        string `json:"item"`
	InHotbar    bool   `json:"inHotbar,omitempty"`
	Quantity    int    `json:"quantity"`
	Description string `json:"description"`
	Note        string `json:"note"`
}

// Patch
type MCPItemPatch struct {
	Item  string `json:"item"`
	Field string `json:"field"`
	Value any    `json:"value"`
	Note  string `json:"note"`
}

// Drop
type MCPItemDrop struct {
	Item string `json:"item"`
	Note string `json:"note"`
}

func (i *MCPInventory) listAll(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, any, error) {
	result, err := i.inventory.List()
	if err != nil {
		slog.Warn("Inventory listAll failed", "error", err)
		return nil, nil, err
	}

	return nil, result, nil
}

func (i *MCPInventory) listHotbar(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, any, error) {
	result, err := i.inventory.ListHotbar()
	if err != nil {
		slog.Warn("Inventory listHotbar failed", "error", err)
		return nil, nil, err
	}

	return nil, result, nil
}

func (i *MCPInventory) itemPut(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPItemPut,
) (*mcp.CallToolResult, any, error) {
	err := i.inventory.Put(inventory.InventoryEntry{
		Item:        input.Item,
		InHotbar:    input.InHotbar,
		Quantity:    input.Quantity,
		Description: input.Description,
	}, input.Note)
	if err != nil {
		slog.Warn("Inventory itemPut failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}

func (i *MCPInventory) itemPatch(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPItemPatch,
) (*mcp.CallToolResult, any, error) {
	err := i.inventory.Patch(input.Item, input.Field, input.Value, input.Note)
	if err != nil {
		slog.Warn("Inventory itemPatch failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}

func (i *MCPInventory) itemDrop(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input MCPItemDrop,
) (*mcp.CallToolResult, any, error) {
	err := i.inventory.Drop(input.Item, input.Note)
	if err != nil {
		slog.Warn("Inventory itemDrop failed", "error", err)
		return nil, nil, err
	}

	return nil, nil, nil
}
