package consensus

import (
	"sync"
	"ticket-payment-cluster/node/core"
)

type Manager struct {
	mu           sync.Mutex // lock to keep the data safe
	nodeID       string     // name of this node
	peers        []string   // other nodes in the cluster
	currentTerm  int64      // current election number
	role         core.Role  // follower, candidate or leader
	votedFor     string     // node we voted for in this term
	lastLogIndex int64      // index of our last log entry
	lastLogTerm  int64      // term of our last log entry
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
	Term        int64  `json:"term"` // current term of the voter
	VoterID     string `json:"voter_id"`
	VoteGranted bool   `json:"vote_granted"`
}

// HandleVoteRequest decides if this node gives its vote to a candidate.
func (m *Manager) HandleVoteRequest(req VoteRequest) VoteResponse {
	m.mu.Lock()
	defer m.mu.Unlock()

	// the answer is no until all checks pass
	resp := VoteResponse{Term: m.currentTerm, VoterID: m.nodeID}

	if req.CandidateID == "" {
		return resp
	}

	// check 1: say no to an old term
	if req.Term < m.currentTerm {
		return resp
	}

	// new term means a new election, so clear the old vote
	if req.Term > m.currentTerm {
		m.currentTerm = req.Term
		m.votedFor = ""
		m.role = core.Follower
		resp.Term = m.currentTerm
	}

	// check 2: say no if we voted for another node
	if m.votedFor != "" && m.votedFor != req.CandidateID {
		return resp
	}

	// check 3: say no if the candidate has older data
	if !m.isLogUpToDate(req) {
		return resp
	}

	m.votedFor = req.CandidateID
	resp.VoteGranted = true
	return resp
}

// SetLastLog saves the index and term of our last log entry.
func (m *Manager) SetLastLog(index int64, term int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastLogIndex = index
	m.lastLogTerm = term
}

// isLogUpToDate checks if the candidate's log is as new as ours.
func (m *Manager) isLogUpToDate(req VoteRequest) bool {
	if req.LastLogTerm != m.lastLogTerm {
		return req.LastLogTerm > m.lastLogTerm
	}
	return req.LastLogIndex >= m.lastLogIndex
}
