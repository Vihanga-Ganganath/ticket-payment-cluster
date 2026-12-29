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

func NewManager(nodeID string, peers []string) *Manager {
	return &Manager{
		nodeID: nodeID,
		peers:  peers,
		role:   core.Follower,
	}
}
