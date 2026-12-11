package garagemcp

import (
	"context"
	"errors"

	"github.com/TaWerKa111/checkin-mcp/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type adapter struct {
	store *store.Store
}

func RunStdio(ctx context.Context, db *store.Store) error {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "checkin",
		Title:   "Check-in Garage",
		Version: "0.1.0",
	}, &mcp.ServerOptions{
		Instructions: "Read-only access to a single-car garage. Monetary fields ending in Kopecks are integers in Russian kopecks (100 kopecks = 1 RUB).",
	})
	(&adapter{store: db}).registerTools(server)
	err := server.Run(ctx, &mcp.StdioTransport{})
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		return nil
	}
	return err
}
