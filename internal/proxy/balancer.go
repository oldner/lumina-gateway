package proxy

import (
	"errors"
	"sync/atomic"
)

var ErrNoPeerAvailable = errors.New("no healthy backends available")

type Balancer interface {
	Next() (*Backend, error)
	AddBackend(*Backend)
}

type RoundRobinBalancer struct {
	backends []*Backend
	index    uint64
}

func NewRoundRobinBalancer() *RoundRobinBalancer {
	return &RoundRobinBalancer{
		backends: make([]*Backend, 0),
	}
}

func (rr *RoundRobinBalancer) AddBackend(b *Backend) {
	rr.backends = append(rr.backends, b)
}

func (rr *RoundRobinBalancer) Next() (*Backend, error) {
	if len(rr.backends) == 0 {
		return nil, ErrNoPeerAvailable
	}

	n := uint64(len(rr.backends))

	next := atomic.AddUint64(&rr.index, 1)

	for i := uint64(0); i < n; i++ {
		idx := (next + i) % n
		if rr.backends[idx].IsAlive() {
			return rr.backends[idx], nil
		}
	}

	return nil, ErrNoPeerAvailable
}
