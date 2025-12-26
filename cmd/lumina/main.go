package main

import (
	"fmt"
	"log"
	"lumina-gateway/lumina-gateway/config"
	"lumina-gateway/lumina-gateway/internal/middleware"
	"lumina-gateway/lumina-gateway/internal/proxy"
	"net/http"
	"net/url"
	"strconv"
)

func main() {
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	lb := proxy.NewRoundRobinBalancer()

	for _, bCfg := range cfg.Backends {
		u, err := url.Parse(bCfg.URL)
		if err != nil {
			log.Fatalf("Invalid backend URL %s: %v", bCfg.URL, err)
		}

		backend := proxy.NewBackend(u)
		lb.AddBackend(backend)

		fmt.Printf("Registered backend: %s\n", bCfg.URL)
	}

	luminaProxy := proxy.NewLuminaProxy(lb)

	handler := middleware.Chain(
		luminaProxy,
		middleware.LoggingMiddleware,
	)

	serverAddr := ":" + strconv.Itoa(cfg.Port)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	fmt.Printf("Lumina Gateway is running on %s\n", serverAddr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
