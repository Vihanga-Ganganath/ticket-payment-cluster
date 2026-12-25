package fault_tolerance

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSendHeartbeatsPostsToPeerEndpoint(t *testing.T) {
	requestReceived := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestReceived <- struct{}{}
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want %q", r.Method, http.MethodPost)
		}
		if r.URL.Path != "/peer/heartbeat" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/peer/heartbeat")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	peerAddress := strings.TrimPrefix(server.URL, "http://")
	manager := NewManager(time.Second, peerAddress)
	manager.sendHeartbeats()

	select {
	case <-requestReceived:
	default:
		t.Fatal("expected a heartbeat request to reach the peer")
	}
}
