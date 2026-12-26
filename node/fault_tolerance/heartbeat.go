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
