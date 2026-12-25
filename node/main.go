package main

import (
	"fmt"
	"net/http"
	"ticket-payment-cluster/node/config"
	"ticket-payment-cluster/node/core"
	"ticket-payment-cluster/node/transport"
)

func main() {
	cfg := config.LoadConfig()
	node := core.NewNode(cfg)

	mux := http.NewServeMux()
	transport.RegisterClientRoutes(mux, node)
	transport.RegisterPeerRoutes(mux, node)

	fmt.Printf("[%s] Node running on :%s | Peers: %v\n", cfg.NodeID, cfg.Port, cfg.Peers)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		panic(err)
	}
}