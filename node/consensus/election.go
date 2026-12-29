package consensus

import (
	"sync"
	"ticket-payment-cluster/node/core"
)

type Manager struct {
	mu          sync.Mutex // lock to keep the data safe
	nodeID      string     // name of this node
	peers       []string   // other nodes in the cluster
	currentTerm int64      // current election number
	role        core.Role  // follower, candidate or leader
	votedFor    string     // node we voted for in this term
}

// NewManager creates a manager that starts as a follower in term 0.
func NewManager(nodeID string, peers []string) *Manager {
	return &Manager{
		nodeID: nodeID,
		peers:  peers,
		role:   core.Follower,
	}
}

// GetCurrentTerm returns the current term.
func (m *Manager) GetCurrentTerm() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.currentTerm
}

// GetRole returns the current role of this node.
func (m *Manager) GetRole() core.Role {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.role
}

// SetRole changes the role of this node.
func (m *Manager) SetRole(r core.Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.role = r
}

// VoteRequest is sent by a candidate to ask for a vote.
type VoteRequest struct {
	Term         int64  `json:"term"`           // election number
	CandidateID  string `json:"candidate_id"`   // node asking for the vote
	LastLogIndex int64  `json:"last_log_index"` // index of its last log entry
	LastLogTerm  int64  `json:"last_log_term"`  // term of its last log entry
}

// VoteResponse is the answer to a vote request.
type VoteResponse struct {
	Term        int64  `json:"term"`         // current term of the voter
	VoterID     string `json:"voter_id"`     // node that gives the answer
	VoteGranted bool   `json:"vote_granted"` // true means yes
}
