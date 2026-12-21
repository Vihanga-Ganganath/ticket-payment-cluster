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