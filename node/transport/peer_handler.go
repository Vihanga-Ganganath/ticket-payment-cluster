package transport

import (
	"net/http"
	"ticket-payment-cluster/node/core"
)

func RegisterPeerRoutes(mux *http.ServeMux, node *core.Node) {
	mux.HandleFunc("/peer/request-vote", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"voter_id": node.Config.NodeID, "vote_granted": true})
	})

	mux.HandleFunc("/peer/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"node_id": node.Config.NodeID, "ack": true})
	})

	mux.HandleFunc("/peer/append-entries", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"node_id": node.Config.NodeID, "success": true})
	})
}