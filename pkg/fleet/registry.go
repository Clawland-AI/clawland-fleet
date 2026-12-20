// Package fleet provides the core Fleet Manager functionality.
package fleet

import (
	"sync"
	"time"
)

// Node represents a registered edge agent.
type Node struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         string            `json:"type"` // picclaw, nanoclaw, microclaw
	Capabilities []string          `json:"capabilities"`
	Location     string            `json:"location,omitempty"`
	LastSeen     time.Time         `json:"last_seen"`
	Status       string            `json:"status"` // online, offline, degraded
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Event represents a fleet event or alert.
type Event struct {
	ID        string    `json:"id"`
	NodeID    string    `json:"node_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// Command represents a command dispatched to an edge node.
type Command struct {
	ID        string    `json:"id"`
	NodeID    string    `json:"node_id"`
	Command   string    `json:"command"`
	Status    string    `json:"status"` // pending, acknowledged, completed, failed
	Timestamp time.Time `json:"timestamp"`
}

// Registry manages registered edge nodes, events, and commands.
type Registry struct {
	mu       sync.RWMutex
	nodes    map[string]*Node
	events   []Event
	commands map[string]*Command
}

// NewRegistry creates a new node registry.
func NewRegistry() *Registry {
	return &Registry{
		nodes:    make(map[string]*Node),
		events:   make([]Event, 0),
		commands: make(map[string]*Command),
	}
}

// Register adds or updates a node in the registry.
func (r *Registry) Register(node *Node) {
	r.mu.Lock()
	defer r.mu.Unlock()
	node.LastSeen = time.Now()
	if node.Status == "" {
		node.Status = "online"
	}
	r.nodes[node.ID] = node
}

// Heartbeat updates the last seen time for a node.
func (r *Registry) Heartbeat(nodeID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n, ok := r.nodes[nodeID]; ok {
		n.LastSeen = time.Now()
		n.Status = "online"
		return true
	}
	return false
}

// List returns all registered nodes.
func (r *Registry) List() []*Node {
	r.mu.RLock()
	defer r.mu.RUnlock()
	nodes := make([]*Node, 0, len(r.nodes))
	for _, n := range r.nodes {
		// Check staleness (offline if > 60 seconds)
		if time.Since(n.LastSeen) > 60*time.Second {
			n.Status = "offline"
		} else if time.Since(n.LastSeen) > 30*time.Second {
			n.Status = "degraded"
		}
		nodes = append(nodes, n)
	}
	return nodes
}

// AddEvent adds an event to the log.
func (r *Registry) AddEvent(ev Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now()
	}
	r.events = append(r.events, ev)
}

// ListEvents returns all recorded events.
func (r *Registry) ListEvents() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copied := make([]Event, len(r.events))
	copy(copied, r.events)
	return copied
}

// AddCommand records a command.
func (r *Registry) AddCommand(cmd *Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if cmd.Timestamp.IsZero() {
		cmd.Timestamp = time.Now()
	}
	if cmd.Status == "" {
		cmd.Status = "acknowledged"
	}
	r.commands[cmd.ID] = cmd
}

// ListCommands returns all commands.
func (r *Registry) ListCommands() []*Command {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmds := make([]*Command, 0, len(r.commands))
	for _, c := range r.commands {
		cmds = append(cmds, c)
	}
	return cmds
}
