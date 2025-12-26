package proxy

import "net/http"

// Gateway represents the primary HTTP handler for Lumina.
// It depends on the Balancer interface.
type Gateway struct {
	balancer Balancer
}

func NewGateway(b Balancer) *Gateway {
	return &Gateway{balancer: b}
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	peer, err := g.balancer.Next()
	if err != nil {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	peer.ReverseProxy.ServeHTTP(w, r)
}
