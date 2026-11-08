package api

import (
    "net/http"

    "github.com/Twinkle661/AgentBackpack/internal/inventory"
    "github.com/Twinkle661/AgentBackpack/internal/wallet"
)

type APIInventory struct {
    inventory inventory.Inventory
}

type APIWallet struct {
    wallet wallet.Wallet
}

func New(
    strInventory inventory.Inventory,
    strWallet wallet.Wallet,
) http.Handler {
    i := &APIInventory{
        inventory: strInventory,
    }
    w := &APIWallet{
        wallet:    strWallet,
    }

    mux := http.NewServeMux()

    // Inventory
    // Lists
    mux.HandleFunc("GET /inventory", i.listAll)
    mux.HandleFunc("GET /inventory/hotbar", i.listHotbar)

    // Acts
    mux.HandleFunc("POST /inventory/{item}", i.itemPut)
    mux.HandleFunc("PATCH /inventory/{item}", i.itemPatch)
    mux.HandleFunc("DELETE /inventory/{item}", i.itemDrop)

    // Inventory Logs ToBe Added...

    // Wallet
    //Lists
    mux.HandleFunc("GET /wallet", w.listAll)
    mux.HandleFunc("GET /wallet/{currency}", w.listCurrency)

    // Acts
    mux.HandleFunc("POST /wallet/{currency}", w.setCurrency)
    mux.HandleFunc("PATCH /wallet/add/{currency}", w.addCurrency)
    mux.HandleFunc("PATCH /wallet/deduct/{currency}", w.deductCurrency)

    // Wallet Logs ToBe Added...

    return mux
}