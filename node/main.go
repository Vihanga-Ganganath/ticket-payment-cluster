package main

import (
	"fmt"
	"net/http"
	"ticket-payment-cluster/node/config"
	"ticket-payment-cluster/node/core"
	"ticket-payment-cluster/node/transport"
)

func withCORS(next http.Handler) http.Handler {//takes our actual router as next and returns the http.handeler with security headers from CORS
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")//tells to the browser that requests coming from any origin or port can take data from this 
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")//tells to the browser this server can send http requests using get post options
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		/*  An HTTP request includes a request line, headers, and an optional body.
			Content-Type identifies the body format (text, form data, JSON), and
			Access-Control-Allow-Headers tells the browser the server permits it on
			cross-origin requests (such as OPTIONS preflight checks). */

		/* 	A CORS preflight check is an automatic OPTIONS request sent by the browser before
			the actual request (such as POST with JSON or DELETE) across different ports (:5500 -> :8081).
			Because older servers only expected simple HTML form submissions, the browser asks first
			to ensure the server permits modern cross-origin API calls before executing them. see more docs/DEV_informstion/Information_prepflight_checks.jpeg*/
		//check CORS_headers file to learn more about Access-Control-Allow-Headers
		
		// Handle browser OPTIONS preflight check early and return 200 OK with CORS headers
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		// Forward actual GET/POST requests to the underlying HTTP router (mux)
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Load node configuration (NODE_ID, PORT, PEERS) from environment variables
	cfg := config.LoadConfig()
	// Initialize the core distributed node state (role, term, clock, and storage)
	node := core.NewNode(cfg)

	// Create HTTP router and register both client-facing and peer-to-peer endpoints
	mux := http.NewServeMux()
	transport.RegisterClientRoutes(mux, node)
	transport.RegisterPeerRoutes(mux, node)

	// Start the HTTP server wrapped with CORS middleware on the configured port
	fmt.Printf("[%s] Node running on :%s | Peers: %v\n", cfg.NodeID, cfg.Port, cfg.Peers)
	if err := http.ListenAndServe(":"+cfg.Port, withCORS(mux)); err != nil {
		panic(err)
	}
}
