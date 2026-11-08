package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Twinkle661/AgentBackpack/internal/config"
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
)

func TestHTTPRESTAndMCP(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	i, _, err := inventory.New(db, config.Config{Inventory: config.InventoryConfig{HotbarSlots: 3}})
	if err != nil {
		t.Fatal(err)
	}
	w, _, err := wallet.New(db)
	if err != nil {
		t.Fatal(err)
	}
	handler := newHTTPHandler(i, w)
	for _, path := range []string{"/inventory", "/wallet"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	for _, tc := range []struct{ name, body string }{
		{"initialize", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`},
		{"tools/list", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`},
		{"tools/call", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"inventory_list","arguments":{}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("MCP-Protocol-Version", "2025-06-18")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%d: %s", rec.Code, rec.Body.String())
			}
			var response struct {
				Result json.RawMessage
				Error  json.RawMessage
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if len(response.Error) != 0 || len(response.Result) == 0 {
				t.Fatal(rec.Body.String())
			}
			var result struct {
				IsError    bool
				Tools      []struct{ Name string }
				ServerInfo struct{ Name string }
			}
			if err := json.Unmarshal(response.Result, &result); err != nil {
				t.Fatal(err)
			}
			if result.IsError {
				t.Fatal(string(response.Result))
			}
			if tc.name == "initialize" && result.ServerInfo.Name != "AgentBackpack" {
				t.Fatal(string(response.Result))
			}
			if tc.name == "tools/list" && len(result.Tools) != 10 {
				t.Fatal(string(response.Result))
			}
		})
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /mcp: %d", rec.Code)
	}
}
