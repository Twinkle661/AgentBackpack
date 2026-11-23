// Command agentbackpack serves an agent's inventory and wallet over REST
// and MCP (Streamable HTTP or stdio).
//
// main is the composition root: it is the only place that knows about
// every package. Dependencies point downward only:
//
//	main → config, store, server, rest, mcptool, inventory, wallet
//	rest, mcptool → inventory, wallet, apperr
//	inventory, wallet → apperr (wallet also money)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Twinkle661/AgentBackpack/internal/config"
	"github.com/Twinkle661/AgentBackpack/internal/inventory"
	"github.com/Twinkle661/AgentBackpack/internal/mcptool"
	"github.com/Twinkle661/AgentBackpack/internal/rest"
	"github.com/Twinkle661/AgentBackpack/internal/server"
	"github.com/Twinkle661/AgentBackpack/internal/store"
	"github.com/Twinkle661/AgentBackpack/internal/wallet"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	defaultCfg := os.Getenv("AGENTBACKPACK_CONFIG")
	if defaultCfg == "" {
		defaultCfg = "config.yaml"
	}
	cfgPath := flag.String("config", defaultCfg, "configuration file (env AGENTBACKPACK_CONFIG)")
	mode := flag.String("mode", "api", "api: REST + MCP over HTTP; mcp: MCP over stdio")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *cfgPath, *mode); err != nil {
		slog.Error("agentbackpack failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfgPath, mode string) error {
	if mode != "api" && mode != "mcp" {
		return fmt.Errorf("invalid mode %q: use api or mcp", mode)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	// Logs go to stderr: stdout carries the protocol in stdio mode.
	level := slog.LevelInfo
	if cfg.Debug {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	if mode == "api" {
		if err := cfg.CheckHTTPAuth(); err != nil {
			return err
		}
	}

	// Storage
	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}
	defer db.Close()
	if err := store.Migrate(ctx, db,
		store.Module{Name: "inventory", Steps: inventory.Schema},
		store.Module{Name: "wallet", Steps: wallet.Schema},
	); err != nil {
		return err
	}

	// Domain
	inv, err := inventory.New(db, cfg.Inventory.HotbarSlots)
	if err != nil {
		return err
	}
	warnings, err := inv.Verify(ctx)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		slog.Warn("inventory check", "warning", w)
	}
	wal := wallet.New(db)
	removed, err := wal.Normalize(ctx)
	if err != nil {
		return err
	}
	if len(removed) > 0 {
		slog.Info("wallet normalised", "removed_zero_balances", removed)
	}

	mcpServer := mcptool.New(inv, wal, mcptool.Options{Version: version, Debug: cfg.Debug})
	if cfg.Debug {
		slog.Warn("debug mode: admin reset is exposed over REST and MCP")
	}

	// Transport
	if mode == "mcp" {
		slog.Info("MCP server starting", "transport", "stdio", "version", version)
		err := mcpServer.Run(ctx, &mcp.StdioTransport{})
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return nil
		}
		return err
	}

	if cfg.Auth.Disabled {
		slog.Warn("HTTP authentication is disabled; keep this server on a trusted network")
	}
	srv := &http.Server{
		Addr: cfg.REST.Addr,
		Handler: server.Handler(server.Options{
			Token: cfg.Auth.Token,
			REST:  rest.New(inv, wal, rest.Options{Debug: cfg.Debug}),
			MCP:   mcpServer,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	serveErr := make(chan error, 1)
	go func() {
		slog.Info("HTTP server starting", "addr", cfg.REST.Addr, "mcp_path", "/mcp", "version", version)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close()
		return err
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
