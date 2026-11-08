package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Twinkle661/AgentBackpack/internal/api"
	"github.com/Twinkle661/AgentBackpack/internal/config"
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/mcpserver"
	"github.com/Twinkle661/AgentBackpack/internal/paths"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	_ "modernc.org/sqlite"
)

func main() {
	configPath := os.Getenv("AGENTBACKPACK_CONFIG")
	if configPath == "" {
		configPath = "config.yaml"
	}
	cfgPath := flag.String("config", configPath, "Configuration file path (AGENTBACKPACK_CONFIG)")
	mode := flag.String("mode", "api", "Server mode: api (REST + HTTP MCP) or mcp (stdio)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *cfgPath, *mode); err != nil {
		slog.Error("AgentBackpack failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfgPath string, mode string) error {
	if mode != "api" && mode != "mcp" {
		return fmt.Errorf("invalid mode %q: use api or mcp", mode)
	}

	// Config
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	p, err := paths.New(cfg.Root)
	if err != nil {
		return err
	}

	level := slog.LevelInfo
	if cfg.Debug {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	// Database
	if err := os.MkdirAll(filepath.Dir(p.DB), 0755); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", p.DB)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		return err
	}

	// Inventory
	i, info, err := inventory.New(db, cfg)
	if err != nil {
		return err
	}
	if info != "" {
		slog.Warn("Inventory verification", "info", info)
	}

	// Wallet
	w, info, err := wallet.New(db)
	if err != nil {
		return err
	}
	if info != "" {
		slog.Info("Wallet normalization", "info", info)
	}

	// Server
	if mode == "mcp" {
		slog.Info("MCP server starting", "transport", "stdio")
		err := mcpserver.New(i, w).Run(ctx, &mcp.StdioTransport{})
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return nil
		}
		return err
	}

	server := &http.Server{
		Addr:              cfg.REST.Addr,
		Handler:           newHTTPHandler(i, w),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("REST and MCP HTTP server starting", "addr", cfg.REST.Addr, "mcp_path", "/mcp")
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return err
		}
		err := <-serverErr
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func newHTTPHandler(i inventory.Inventory, w wallet.Wallet) http.Handler {
	server := mcpserver.New(i, w)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux := http.NewServeMux()
	mux.Handle("/mcp", http.NewCrossOriginProtection().Handler(mcpHandler))
	mux.Handle("/", api.New(i, w))
	return mux
}
