package transport

import (
	"net/http"
	"ticket-payment-cluster/node/core"
)

// RegisterPeerRoutes attaches internal node-to-node consensus endpoints to mux.
// Current handlers return stub acknowledgements and do not yet validate terms or mutate node state.

func RegisterPeerRoutes(mux *http.ServeMux, node *core.Node) {
	// Stub election endpoint: should validate candidate term/log before granting a vote.
	mux.HandleFunc("/peer/request-vote", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"voter_id": node.Config.NodeID, "vote_granted": true})
	})

	// Stub keepalive endpoint: should reset follower election timer and reconcile leader term.
	mux.HandleFunc("/peer/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"node_id": node.Config.NodeID, "ack": true})
	})

	// Stub replication endpoint: should append log entries after consistency checks.
	mux.HandleFunc("/peer/append-entries", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"node_id": node.Config.NodeID, "success": true})
	})
}