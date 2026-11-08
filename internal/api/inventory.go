package api

import (
	"log/slog"
    "net/http"
	"encoding/json"
    "github.com/Twinkle661/AgentBackpack/internal/inventory"
)

// Lists
func (i *APIInventory) listAll(
    w http.ResponseWriter,
    r *http.Request,
) {
    result, err := i.inventory.List()
    if err != nil {
        slog.Warn("Inventory listAll failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(result)
}

func (i *APIInventory) listHotbar(
    w http.ResponseWriter,
    r *http.Request,
) {

    result, err := i.inventory.ListHotbar()
    if err != nil {
        slog.Warn("Inventory ListHotbar failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(result)
}

// Acts
// Put
type APIItemPut struct {
	InHotbar bool		`json:"inHotbar"`
	Quantity int		`json:"quantity"`
	Description string	`json:"description"`
	Note string			`json:"note"`
}

func (i *APIInventory) itemPut(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APIItemPut

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Inventory PutItem failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    item := r.PathValue("item")

	newEntry := inventory.InventoryEntry{
		Item: item,
		InHotbar: input.InHotbar,
		Quantity: input.Quantity,
		Description: input.Description,
	}

    err = i.inventory.Put(newEntry, input.Note)
    if err != nil {
        slog.Warn("Inventory PutItem failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}

//Patch
type APIItemPatch struct {
	Field string		`json:"field"`
	Value any		`json:"value"`
	Note string		`json:"note"`
}

func (i *APIInventory) itemPatch(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APIItemPatch

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Inventory PatchItem failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    item := r.PathValue("item")

    err = i.inventory.Patch(
		item,
		input.Field,
		input.Value,
		input.Note,
	)
    if err != nil {
        slog.Warn("Inventory PutItem failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}

//Drop

type APIItemDrop struct {
	Note string		`json:"note"`
}

func (i *APIInventory) itemDrop(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APIItemDrop

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Inventory DropItem failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    item := r.PathValue("item")

    err = i.inventory.Drop(
		item,
		input.Note,
	)
    if err != nil {
        slog.Warn("Inventory DropItem failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}