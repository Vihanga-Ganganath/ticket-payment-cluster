package core

type Role string

const (
	Follower  Role = "FOLLOWER"
	Candidate Role = "CANDIDATE"
	Leader    Role = "LEADER"
)

type LogEntry struct {
	Index     int64  `json:"index"`
	Term      int64  `json:"term"`
	Timestamp int64  `json:"timestamp"`
	Command   string `json:"command"` // "HOLD_SEAT", "PAY_CONFIRM"
	Payload   string `json:"payload"`
}

// Role 1: Time & Ordering
type ClockManager interface {
	NextTimestamp() int64
	UpdateClock(receivedTs int64) int64
	GetCurrentTime() int64
}

// Role 2: Consensus
type ConsensusManager interface {
	StartElection()
	GetCurrentTerm() int64
	GetRole() Role
	SetRole(r Role)
}

// Role 3: Fault Tolerance
type FaultToleranceManager interface {
	StartHeartbeatLoop()
	RecordHeartbeat()
	IsLeaderAlive() bool
}

// Role 4: Replication & Domain
type ReplicationManager interface {
	ReplicateEntry(entry LogEntry) bool
	ApplyEntry(entry LogEntry) error
}