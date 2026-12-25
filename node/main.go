package main

import (
	"fmt"
	"net/http"
	"ticket-payment-cluster/node/config"
	"ticket-payment-cluster/node/core"
	"ticket-payment-cluster/node/fault_tolerance"
	"ticket-payment-cluster/node/transport"
	"time"
)

func main() {
	cfg := config.LoadConfig()
	node := core.NewNode(cfg)
	heartbeatManager := fault_tolerance.NewManager(3*time.Second, cfg.Peers...)

	mux := http.NewServeMux()
	transport.RegisterClientRoutes(mux, node)
	transport.RegisterPeerRoutes(mux, node, heartbeatManager)
	heartbeatManager.StartHeartbeatLoop()

	fmt.Printf("[%s] Node running on :%s | Peers: %v\n", cfg.NodeID, cfg.Port, cfg.Peers)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		panic(err)
	}
}