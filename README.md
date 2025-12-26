
# Lumina Gateway

Lumina is a high-performance, "lite" API Gateway and Load Balancer written in Go. It serves as a single entry point for microservices, handling traffic routing, load balancing, and health monitoring.

## Features

-   **Dynamic Round Robin:** Load balances requests across multiple backends using atomic counters.
    
-   **Custom Reverse Proxy:** Leveraging Go's `httputil.ReverseProxy` for efficient streaming.
    
-   **Middleware Support:** Extensible architecture for authentication, logging, and rate limiting.
    
-   **Active Health Checks:** (Coming next) Background monitoring of backend availability.
    

## Running the Project

1.  Configure your backends in `config.json`.
    
2.  Start the gateway: `go run cmd/lumina/main.go`
    
3.  Send requests to `localhost:8080`.
