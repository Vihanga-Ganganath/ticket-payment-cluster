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
			m.sendHeartbeatToPeer(peer)
		}  // Gives the peers address to go 
	}
	peers.Wait() // Waiting for all peers
}
