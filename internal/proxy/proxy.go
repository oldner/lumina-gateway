package proxy

import "net/http"

type LuminaProxy struct {
	balancer Balancer
}

func NewLuminaProxy(b Balancer) *LuminaProxy {
	return &LuminaProxy{
		balancer: b,
	}
}

func (p *LuminaProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	target, err := p.balancer.Next()
	if err != nil {
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	target.ReverseProxy.ServeHTTP(w, r)
}
