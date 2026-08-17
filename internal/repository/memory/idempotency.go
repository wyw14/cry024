package memory

import (
	"context"
)

func (s *Store) DoIdempotent(ctx context.Context, scope string, fn func() (string, error)) (string, error) {
	if err := checkContext(ctx); err != nil {
		return "", err
	}
	s.idemMu.Lock()
	if existing, ok := s.idem[scope]; ok {
		s.idemMu.Unlock()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-existing.done:
		}
		return existing.value, existing.err
	}
	result := &idemResult{done: make(chan struct{})}
	s.idem[scope] = result
	s.idemMu.Unlock()

	value, err := fn()

	result.value = value
	result.err = err

	s.idemMu.Lock()
	if err != nil {
		if cur, ok := s.idem[scope]; ok && cur == result {
			delete(s.idem, scope)
		}
	}
	s.idemMu.Unlock()

	close(result.done)
	return value, err
}
