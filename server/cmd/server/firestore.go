package main

import (
	"context"

	"campuspay/server/internal/config"
	"campuspay/server/internal/storage"
	"campuspay/server/internal/storage/gcp"
)

func newFirestoreStore(ctx context.Context, cfg config.Config) (storage.Store, error) {
	return gcp.NewFirestore(ctx, cfg.FirestoreProject, cfg.FirestoreCollection)
}
