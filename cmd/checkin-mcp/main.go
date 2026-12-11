package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/TaWerKa111/checkin-mcp/internal/garagemcp"
	"github.com/TaWerKa111/checkin-mcp/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("checkin-mcp", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if len(os.Args) != 1 {
		return errors.New("usage: DATA_DIR=/path/to/garage-data checkin-mcp")
	}
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		return errors.New("set DATA_DIR to the directory containing checkin.sqlite")
	}

	db, err := store.OpenReadOnly(ctx, filepath.Join(dataDir, "checkin.sqlite"))
	if err != nil {
		return fmt.Errorf("open garage database: %w", err)
	}
	defer db.DB.Close()
	return garagemcp.RunStdio(ctx, db)
}
