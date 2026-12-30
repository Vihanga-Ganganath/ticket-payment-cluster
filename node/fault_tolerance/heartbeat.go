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
func (m *Manager) StartHeartbeatLoop() {
	m.loopOnce.Do(func() {
		interval := m.timeout / 3
		if interval <= 0 {
			interval = time.Second
		}

		// Background task for tikcs and heartbeats
		go func() {
			m.sendHeartbeats()

			ticker := time.NewTicker(interval) // Giving the singla for every interval
			defer ticker.Stop()

			for range ticker.C { //Run the loop for every interval
				m.sendHeartbeats()
			}
		}() // Close go func and run at the same time
	})
}

func (m *Manager) sendHeartbeats() {
	if len(m.peers) == 0 {
		return
	}

	var peers sync.WaitGroup // A counter that store the peers count related to requests 
	// peers not equal to m.peers
	for _, peer := range m.peers { // Taking the addresses from peers list to peer by removing the index by _
		peers.Add(1)
		go func(peer string) {
			defer peers.Done()
			m.sendHeartbeatToPeer(peer)
		}(peer)  // Gives the peers address to go 
	}
	peers.Wait() // Waiting for all peers
}

func (m *Manager) sendHeartbeatToPeer(peer string) { // Taking a  node address
	address := strings.TrimSpace(peer) // Removig unnecessary spaces 
	if address == "" {
		log.Printf("heartbeat: skipping empty peer address")
		return
	}
	if !strings.Contains(address, "://") { // Add http:// if there is not :// in address
		address = "http://" + address
	}
	address = strings.TrimRight(address, "/") + "/peer/heartbeat" // Removing / at the end and add those

	request, err := http.NewRequest(http.MethodPost, address, nil) // Creating post requast for that address(URL)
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

