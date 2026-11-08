package api

import (
	"log/slog"
    "net/http"
	"encoding/json"
    "github.com/Twinkle661/AgentBackpack/internal/wallet"
)

// Lists
func (wal *APIWallet) listAll(
    w http.ResponseWriter,
    r *http.Request,
) {
    result, err := wal.wallet.List()
    if err != nil {
        slog.Warn("Walllet listAll failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(result)
}

func (wal *APIWallet) listCurrency(
    w http.ResponseWriter,
    r *http.Request,
) {
    currency := r.PathValue("currency")

    result, err := wal.wallet.ListCurrency(currency)
    if err != nil {
        slog.Warn("Walllet listCurrency failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(result)
}

// Acts
// Set

type APICurrencySet struct {
	Amount	int64	`json:"currency"`
	Note	string	`json:"note"`
	Force	bool	`json:"force"`
}

func (wal *APIWallet) setCurrency(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APICurrencySet

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Walllet SetCurrency failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    currency := r.PathValue("currency")

	newEntry := wallet.WalletEntry{
		Currency: currency,
		Amount: input.Amount,
	}

    err = wal.wallet.Set(newEntry, input.Note, input.Force)
    if err != nil {
        slog.Warn("Walllet SetCurrency failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}

type APICurrencyAlt struct {
	Delta	int64	`json:"currency"`
	Note	string	`json:"note"`
}

// Add
func (wal *APIWallet) addCurrency(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APICurrencyAlt

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Walllet AddCurrency failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    currency := r.PathValue("currency")

    err = wal.wallet.Add(
		currency,
		input.Delta,
		input.Note,
	)
    if err != nil {
        slog.Warn("Walllet AddCurrency failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}

// Deduct
func (wal *APIWallet) deductCurrency(
    w http.ResponseWriter,
    r *http.Request,
) {
	var input APICurrencyAlt

    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        slog.Warn("Walllet DeductCurrency failed", "error", err)
        http.Error(w, "Invalid JSON", 400)
        return
    }

    currency := r.PathValue("currency")

    err = wal.wallet.Deduct(
		currency,
		input.Delta,
		input.Note,
	)
    if err != nil {
        slog.Warn("Walllet DeductCurrency failed", "error", err)
        http.Error(w, err.Error(), 500)
        return
    }

    w.WriteHeader(201)
}