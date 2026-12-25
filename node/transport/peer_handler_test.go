package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ticket-payment-cluster/node/config"
	"ticket-payment-cluster/node/core"
)

type heartbeatRecorder struct {
	received int
}

func (r *heartbeatRecorder) StartHeartbeatLoop() {}

func (r *heartbeatRecorder) RecordHeartbeat() {
	r.received++
}

func (r *heartbeatRecorder) IsLeaderAlive() bool {
	return r.received > 0
}

func TestPeerHeartbeatRecordsIncomingHeartbeat(t *testing.T) {
	node := core.NewNode(config.Config{NodeID: "node1"})
	manager := &heartbeatRecorder{}
	mux := http.NewServeMux()
	RegisterPeerRoutes(mux, node, manager)

	request := httptest.NewRequest(http.MethodPost, "/peer/heartbeat", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if manager.received != 1 {
		t.Fatalf("recorded heartbeats = %d, want 1", manager.received)
	}
}
