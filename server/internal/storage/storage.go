// Package storage persists transactions. Two implementations share one interface:
// a JSON file for APP_ENV=local and Google Cloud Firestore for APP_ENV=production.
package storage

import (
	"context"
	"errors"

	"campuspay/server/internal/model"
)

var (
	ErrNotFound = errors.New("transaction not found")
	ErrExists   = errors.New("transaction already exists")
)

type Store interface {
	// Create saves a new transaction; ErrExists if the reference id is taken.
	Create(ctx context.Context, t *model.Transaction) error
	// Get returns a copy of the transaction or ErrNotFound.
	Get(ctx context.Context, referenceID string) (*model.Transaction, error)
	// Settle moves a PENDING transaction to its final status atomically.
	// If the transaction is no longer PENDING it is returned unchanged, so a webhook
	// and a status poll racing each other can never overwrite a final result.
	Settle(ctx context.Context, referenceID string, status model.Status, financialTxID, reason string) (*model.Transaction, error)
	Close() error
}
