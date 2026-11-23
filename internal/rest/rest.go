// Package rest exposes the inventory and wallet over JSON HTTP.
//
// Conventions:
//   - JSON keys are snake_case; list responses are wrapped in an object.
//   - Errors are {"error": {"kind": "...", "message": "..."}} with
//     400 invalid, 404 not_found, 409 conflict, 500 internal.
//   - Every write needs a note: in the JSON body, or ?note= for DELETE.
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
)

const maxBodyBytes = 64 << 10

type Options struct {
	// Debug exposes POST /admin/reset.
	Debug bool
}

type handler struct {
	inv *inventory.Inventory
	wal *wallet.Wallet
}

func New(inv *inventory.Inventory, wal *wallet.Wallet, opts Options) http.Handler {
	h := &handler{inv: inv, wal: wal}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /inventory/items", h.listItems)
	mux.HandleFunc("POST /inventory/items", h.putItem)
	mux.HandleFunc("GET /inventory/items/{name}", h.getItem)
	mux.HandleFunc("PATCH /inventory/items/{name}", h.updateItem)
	mux.HandleFunc("DELETE /inventory/items/{name}", h.dropItem)
	mux.HandleFunc("GET /inventory/hotbar", h.hotbar)
	mux.HandleFunc("GET /inventory/logs", h.inventoryLogs)

	mux.HandleFunc("GET /wallet/balances", h.listBalances)
	mux.HandleFunc("GET /wallet/balances/{currency}", h.getBalance)
	mux.HandleFunc("PUT /wallet/balances/{currency}", h.setBalance)
	mux.HandleFunc("POST /wallet/balances/{currency}/add", h.addBalance)
	mux.HandleFunc("POST /wallet/balances/{currency}/deduct", h.deductBalance)
	mux.HandleFunc("GET /wallet/logs", h.walletLogs)

	if opts.Debug {
		mux.HandleFunc("POST /admin/reset", h.reset)
	}
	return mux
}

// ---- inventory ----

type itemsResponse struct {
	Items []inventory.Item `json:"items"`
}

type hotbarResponse struct {
	Items []inventory.Item `json:"items"`
	Slots int              `json:"slots"`
}

type itemResponse struct {
	Item inventory.Item `json:"item"`
	// Removed is true when the quantity reached 0 and the item was deleted.
	Removed bool `json:"removed"`
}

type putItemRequest struct {
	Name        string `json:"name"`
	InHotbar    bool   `json:"in_hotbar"`
	Quantity    int64  `json:"quantity"`
	Description string `json:"description"`
	Note        string `json:"note"`
}

type updateItemRequest struct {
	InHotbar    *bool   `json:"in_hotbar"`
	Quantity    *int64  `json:"quantity"`
	Description *string `json:"description"`
	Note        string  `json:"note"`
}

func (h *handler) listItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inv.List(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, itemsResponse{Items: items})
}

func (h *handler) hotbar(w http.ResponseWriter, r *http.Request) {
	items, err := h.inv.Hotbar(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, hotbarResponse{Items: items, Slots: h.inv.HotbarSlots()})
}

func (h *handler) getItem(w http.ResponseWriter, r *http.Request) {
	it, err := h.inv.Get(r.Context(), r.PathValue("name"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, itemResponse{Item: it})
}

func (h *handler) putItem(w http.ResponseWriter, r *http.Request) {
	var req putItemRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	it, err := h.inv.Put(r.Context(), inventory.Item{
		Name:        req.Name,
		InHotbar:    req.InHotbar,
		Quantity:    req.Quantity,
		Description: req.Description,
	}, req.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/inventory/items/"+url.PathEscape(it.Name))
	writeJSON(w, http.StatusCreated, itemResponse{Item: it})
}

func (h *handler) updateItem(w http.ResponseWriter, r *http.Request) {
	var req updateItemRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	it, err := h.inv.Update(r.Context(), r.PathValue("name"), inventory.Patch{
		InHotbar:    req.InHotbar,
		Quantity:    req.Quantity,
		Description: req.Description,
	}, req.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, itemResponse{Item: it, Removed: it.Quantity == 0})
}

func (h *handler) dropItem(w http.ResponseWriter, r *http.Request) {
	if err := h.inv.Drop(r.Context(), r.PathValue("name"), r.URL.Query().Get("note")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type inventoryLogsResponse struct {
	Logs []inventory.LogEntry `json:"logs"`
}

func (h *handler) inventoryLogs(w http.ResponseWriter, r *http.Request) {
	limit, err := limitParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	logs, err := h.inv.Logs(r.Context(), limit)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, inventoryLogsResponse{Logs: logs})
}

// ---- wallet ----

type balancesResponse struct {
	Balances []wallet.Balance `json:"balances"`
}

type balanceResponse struct {
	Balance wallet.Balance `json:"balance"`
	// Removed is true when the balance reached 0 and was deleted.
	Removed bool `json:"removed"`
}

type setBalanceRequest struct {
	Amount string `json:"amount"`
	Note   string `json:"note"`
	Force  bool   `json:"force"`
}

type changeBalanceRequest struct {
	Delta string `json:"delta"`
	Note  string `json:"note"`
}

func (h *handler) listBalances(w http.ResponseWriter, r *http.Request) {
	bs, err := h.wal.List(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, balancesResponse{Balances: bs})
}

func (h *handler) getBalance(w http.ResponseWriter, r *http.Request) {
	b, err := h.wal.Get(r.Context(), r.PathValue("currency"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, balanceResponse{Balance: b})
}

func (h *handler) setBalance(w http.ResponseWriter, r *http.Request) {
	var req setBalanceRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	b, err := h.wal.Set(r.Context(), r.PathValue("currency"), req.Amount, req.Note, req.Force)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, balanceResponse{Balance: b})
}

func (h *handler) addBalance(w http.ResponseWriter, r *http.Request) {
	h.changeBalance(w, r, h.wal.Add)
}

func (h *handler) deductBalance(w http.ResponseWriter, r *http.Request) {
	h.changeBalance(w, r, h.wal.Deduct)
}

type changeFunc func(ctx context.Context, currency, delta, note string) (wallet.Balance, error)

func (h *handler) changeBalance(w http.ResponseWriter, r *http.Request, fn changeFunc) {
	var req changeBalanceRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	b, err := fn(r.Context(), r.PathValue("currency"), req.Delta, req.Note)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, balanceResponse{Balance: b, Removed: b.Zero()})
}

type walletLogsResponse struct {
	Logs []wallet.LogEntry `json:"logs"`
}

func (h *handler) walletLogs(w http.ResponseWriter, r *http.Request) {
	limit, err := limitParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	logs, err := h.wal.Logs(r.Context(), limit)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, walletLogsResponse{Logs: logs})
}

// ---- admin (debug only) ----

type resetRequest struct {
	Target string `json:"target"`
	Note   string `json:"note"`
}

func (h *handler) reset(w http.ResponseWriter, r *http.Request) {
	var req resetRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	var err error
	switch req.Target {
	case "inventory":
		err = h.inv.Reset(r.Context(), req.Note)
	case "wallet":
		err = h.wal.Reset(r.Context(), req.Note)
	default:
		err = apperr.Invalidf(`target must be "inventory" or "wallet"`)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- plumbing ----

type errorBody struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

var statusByKind = map[apperr.Kind]int{
	apperr.Invalid:  http.StatusBadRequest,
	apperr.NotFound: http.StatusNotFound,
	apperr.Conflict: http.StatusConflict,
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	kind := apperr.KindOf(err)
	status, ok := statusByKind[kind]
	if !ok {
		status = http.StatusInternalServerError
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	} else {
		slog.Debug("request rejected", "method", r.Method, "path", r.URL.Path, "kind", kind, "error", err)
	}
	writeJSON(w, status, errorResponse{Error: errorBody{Kind: kind.String(), Message: apperr.Public(err)}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Debug("write response", "error", err)
	}
}

// decode reads exactly one JSON object, rejecting unknown fields.
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return apperr.Invalidf("request body exceeds %d bytes", maxBodyBytes)
		}
		return apperr.Invalidf("invalid JSON body: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.Invalidf("request body must be a single JSON object")
	}
	return nil
}

func limitParam(r *http.Request) (int, error) {
	s := r.URL.Query().Get("limit")
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, apperr.Invalidf("limit must be an integer, got %q", s)
	}
	return n, nil
}
