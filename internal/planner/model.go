package planner

import "time"

type Metadata struct {
	Version     string    `json:"version"`
	LastFlushed time.Time `json:"last_flushed"`
}

type Node struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	ParentID    string   `json:"parent_id"`
	ChildrenIDs []string `json:"children_ids"`
}

type State struct {
	Metadata Metadata        `json:"metadata"`
	Nodes    map[string]*Node `json:"nodes"`
}
