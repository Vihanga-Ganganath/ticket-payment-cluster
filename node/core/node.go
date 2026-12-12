package core

import "ticket-payment-cluster/node/config"

type Node struct {
	Config      config.Config
	CurrentRole Role
	CurrentTerm int64
	LeaderID    string
	Log         []LogEntry
}

func NewNode(cfg config.Config) *Node {
	return &Node{
		Config:      cfg,
		CurrentRole: Follower,
		CurrentTerm: 0,
		Log:         make([]LogEntry, 0),
	}
}