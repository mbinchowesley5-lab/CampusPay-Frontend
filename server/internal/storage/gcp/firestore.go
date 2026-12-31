// Package gcp is the Google Cloud Firestore implementation of storage.Store.
package gcp

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"campuspay/server/internal/model"
	"campuspay/server/internal/storage"
)

// Firestore stores one document per transaction, with the reference id as document id.
// Credentials come from Application Default Credentials: on Cloud Run that is the
// service account attached to the service; on a laptop run `gcloud auth application-default login`.
type Firestore struct {
	client *firestore.Client
	col    *firestore.CollectionRef
}

func NewFirestore(ctx context.Context, projectID, collection string) (*Firestore, error) {
	if projectID == "" {
		projectID = firestore.DetectProjectID
	}
	c, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return &Firestore{client: c, col: c.Collection(collection)}, nil
}

func (f *Firestore) Create(ctx context.Context, t *model.Transaction) error {
	_, err := f.col.Doc(t.ReferenceID).Create(ctx, t)
	if status.Code(err) == codes.AlreadyExists {
		return storage.ErrExists
	}
	return err
}

func (f *Firestore) Get(ctx context.Context, id string) (*model.Transaction, error) {
	snap, err := f.col.Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var t model.Transaction
	if err := snap.DataTo(&t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (f *Firestore) Settle(ctx context.Context, id string, st model.Status, ftid, reason string) (*model.Transaction, error) {
	ref := f.col.Doc(id)
	var out model.Transaction
	err := f.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		snap, err := tx.Get(ref)
		if err != nil {
			return err
		}
		if err := snap.DataTo(&out); err != nil {
			return err
		}
		if out.Status != model.StatusPending {
			return nil // already final: leave it alone
		}
		now := time.Now().UTC()
		out.Status, out.FinancialTransactionID, out.Reason, out.UpdatedAt = st, ftid, reason, now
		return tx.Update(ref, []firestore.Update{
			{Path: "status", Value: string(st)},
			{Path: "financialTransactionId", Value: ftid},
			{Path: "reason", Value: reason},
			{Path: "updatedAt", Value: now},
		})
	})
	if status.Code(err) == codes.NotFound {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (f *Firestore) Close() error { return f.client.Close() }
