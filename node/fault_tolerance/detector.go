// Declares this file as part of the "fault_tolerance" package
package fault_tolerance 

// Importing go tools
import (
	"sync" // Helps stop two parts of the program from clashing.
	"time" // Helps us work with time and seconds.

// failure detection, heartbeats, and recovery.
type Manager struct {
	mu            sync.Mutex    // A lock so only one task changes the time at once.
	lastHeartbeat time.Time     // The last time we heard from the leader.
	timeout       time.Duration // How long we wait before thinking the leader is down.
}

// Creating New Manager Function
func NewManager(timeout time.Duration) *Manager { // *Manager :- We are changing the same address (OUTPUT)
	return &Manager{ // Makes the Manager and take it address
		lastHeartbeat: time.Now(), // Starts the clock at right now.
		timeout:       timeout,    // Saves the wait time you gave it.
	}
}

// RecordHeartbeat saves the time when the leader checks in.
func (m *Manager) RecordHeartbeat() { // A function that belongs to Manager.
	m.mu.Lock()                  // Lock the door so nothing else messes with the time.
	defer m.mu.Unlock()          // Remember to unlock the door when this function ends.
	m.lastHeartbeat = time.Now() // Update the last heard time to right now.
}

// IsLeaderAlive checks if the leader is still answering in time.
func (m *Manager) IsLeaderAlive() bool { // Gives back true (alive) or false (too late).
	m.mu.Lock()                                    // Lock the door so the time doesn't change while we check it.
	defer m.mu.Unlock()                            // Remember to unlock the door when this function ends.
	return time.Since(m.lastHeartbeat) < m.timeout // True if the time passed is still smaller than the limit.
}