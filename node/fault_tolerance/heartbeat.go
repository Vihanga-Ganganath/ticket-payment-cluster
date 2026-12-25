package fault_tolerance

import (
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// StartHeartbeatLoop launches the background goroutine that periodically
// sends heartbeats to all configured peers. It starts at most once per Manager.
func (m *Manager) StartHeartbeatLoop() {
	m.loopOnce.Do(func() {
		interval := m.timeout / 3
		if interval <= 0 {
			interval = time.Second
		}

		go func() {
			m.sendHeartbeats()

			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for range ticker.C {
				m.sendHeartbeats()
			}
		}()
	})
}

func (m *Manager) sendHeartbeats() {
	if len(m.peers) == 0 {
		return
	}

	var peers sync.WaitGroup
	for _, peer := range m.peers {
		peers.Add(1)
		go func(peer string) {
			defer peers.Done()
			m.sendHeartbeatToPeer(peer)
		}(peer)
	}
	peers.Wait()
}

func (m *Manager) sendHeartbeatToPeer(peer string) {
	address := strings.TrimSpace(peer)
	if address == "" {
		log.Printf("heartbeat: skipping empty peer address")
		return
	}
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	address = strings.TrimRight(address, "/") + "/peer/heartbeat"

	request, err := http.NewRequest(http.MethodPost, address, nil)
	if err != nil {
		log.Printf("heartbeat: create request for %q: %v", peer, err)
		return
	}

	client := m.client
	if client == nil {
		client = &http.Client{Timeout: time.Second}
	}

	response, err := client.Do(request)
	if err != nil {
		log.Printf("heartbeat: send to %q: %v", peer, err)
		return
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			log.Printf("heartbeat: close response from %q: %v", peer, err)
		}
	}()

	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		log.Printf("heartbeat: read response from %q: %v", peer, err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		log.Printf("heartbeat: peer %q returned status %s", peer, response.Status)
	}
}
