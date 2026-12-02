package fake

import (
	"context"
	"fmt"
	"sync"

	"github.com/andon-samuel/campuspay/backend/internal/providers"
)

type Provider struct {
	mu     sync.Mutex
	n      int
	states map[string]providers.Status
}

func New() *Provider {
	return &Provider{states: map[string]providers.Status{}}
}

// Phones ending in 0 fail, all others succeed.
func (p *Provider) Collect(_ context.Context, req providers.CollectRequest) (providers.CollectResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.n++
	ref := fmt.Sprintf("fake-%d", p.n)
	st := providers.StatusSuccess
	if len(req.Phone) > 0 && req.Phone[len(req.Phone)-1] == '0' {
		st = providers.StatusFailed
	}
	p.states[ref] = st
	return providers.CollectResult{ProviderRef: ref, Status: providers.StatusPending}, nil
}

func (p *Provider) Status(_ context.Context, ref string) (providers.Status, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	st, ok := p.states[ref]
	if !ok {
		return "", fmt.Errorf("unknown reference %s", ref)
	}
	return st, nil
}