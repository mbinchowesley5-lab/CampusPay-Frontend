package storage

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"campuspay/server/internal/model"
)

func txn(id string) *model.Transaction {
	return &model.Transaction{ReferenceID: id, Status: model.StatusPending, FeeIDs: []string{"a"}, CreatedAt: time.Now()}
}

func TestLocalPersistsAcrossReopen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "t.json")
	ctx := context.Background()
	s, err := NewLocal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, txn("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, txn("1")); err != ErrExists {
		t.Fatalf("duplicate: %v", err)
	}
	s.Settle(ctx, "1", model.StatusSuccessful, "FT123", "")

	s2, err := NewLocal(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s2.Get(ctx, "1")
	if err != nil || got.Status != model.StatusSuccessful || got.FinancialTransactionID != "FT123" {
		t.Fatalf("after reopen: %+v %v", got, err)
	}
	if _, err := s2.Get(ctx, "nope"); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestSettleOnlyOnce(t *testing.T) {
	s, _ := NewLocal(filepath.Join(t.TempDir(), "t.json"))
	ctx := context.Background()
	s.Create(ctx, txn("1"))
	var wg sync.WaitGroup
	for _, st := range []model.Status{model.StatusSuccessful, model.StatusFailed} {
		wg.Add(1)
		go func() { defer wg.Done(); s.Settle(ctx, "1", st, "", "") }()
	}
	wg.Wait()
	first, _ := s.Get(ctx, "1")
	again, _ := s.Settle(ctx, "1", model.StatusFailed, "", "late")
	if again.Status != first.Status || first.Status == model.StatusPending {
		t.Fatalf("final status must never change: first=%s again=%s", first.Status, again.Status)
	}
}
