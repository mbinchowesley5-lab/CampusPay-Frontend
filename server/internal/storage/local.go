package storage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"campuspay/server/internal/model"
)

// Local keeps everything in one JSON file. For development only.
type Local struct {
	mu   sync.Mutex
	path string
	data map[string]*model.Transaction
}

func NewLocal(path string) (*Local, error) {
	l := &Local{path: path, data: map[string]*model.Transaction{}}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &l.data); err != nil {
			return nil, err
		}
	}
	return l, nil
}

func (l *Local) flush() error {
	b, err := json.MarshalIndent(l.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, l.path) // atomic: a crash never leaves a half-written file
}

func clone(t *model.Transaction) *model.Transaction {
	c := *t
	c.FeeIDs = append([]string(nil), t.FeeIDs...)
	return &c
}

func (l *Local) Create(_ context.Context, t *model.Transaction) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.data[t.ReferenceID]; ok {
		return ErrExists
	}
	l.data[t.ReferenceID] = clone(t)
	return l.flush()
}

func (l *Local) Get(_ context.Context, id string) (*model.Transaction, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.data[id]
	if !ok {
		return nil, ErrNotFound
	}
	return clone(t), nil
}

func (l *Local) Settle(_ context.Context, id string, status model.Status, ftid, reason string) (*model.Transaction, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.data[id]
	if !ok {
		return nil, ErrNotFound
	}
	if t.Status != model.StatusPending {
		return clone(t), nil
	}
	t.Status, t.FinancialTransactionID, t.Reason, t.UpdatedAt = status, ftid, reason, time.Now().UTC()
	if err := l.flush(); err != nil {
		return nil, err
	}
	return clone(t), nil
}

func (l *Local) Close() error { return nil }
