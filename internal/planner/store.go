package planner

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sync"
	"time"
)

func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type Store struct {
	mu       sync.RWMutex
	state    *State
	filePath string
}

func NewStore(filePath string) (*Store, error) {
	s := &Store{
		filePath: filePath,
		state: &State{
			Metadata: Metadata{
				Version: "1.0",
			},
			Nodes: make(map[string]*Node),
		},
	}

	if _, err := os.Stat(filePath); err == nil {
		if err := s.Load(); err != nil {
			return nil, err
		}
	}

	return s, nil
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := ioutil.ReadFile(s.filePath)
	if err != nil {
		return fmt.Errorf("failed to read data file: %w", err)
	}

	if err := json.Unmarshal(data, s.state); err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return nil
}

func (s *Store) Flush() error {
	s.mu.RLock()
	s.state.Metadata.LastFlushed = time.Now()
	data, err := json.MarshalIndent(s.state, "", "  ")
	s.mu.RUnlock()

	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	tmpFile := s.filePath + ".tmp"
	if err := ioutil.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write tmp file: %w", err)
	}

	if err := os.Rename(tmpFile, s.filePath); err != nil {
		return fmt.Errorf("failed to rename tmp file: %w", err)
	}

	return nil
}

func (s *Store) GetState() *State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Store) GetNode(id string) (*Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.state.Nodes[id]
	return n, ok
}

func (s *Store) AddNode(node *Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if node.ID == "" {
		node.ID = generateID()
	}

	if _, ok := s.state.Nodes[node.ID]; ok {
		return fmt.Errorf("node with ID %s already exists", node.ID)
	}

	if node.ParentID != "" {
		parent, ok := s.state.Nodes[node.ParentID]
		if !ok {
			return fmt.Errorf("parent node with ID %s not found", node.ParentID)
		}
		// Check sibling name uniqueness
		for _, cid := range parent.ChildrenIDs {
			if s.state.Nodes[cid].Name == node.Name {
				return fmt.Errorf("node with name %s already exists in this parent", node.Name)
			}
		}
		parent.ChildrenIDs = append(parent.ChildrenIDs, node.ID)
	} else {
		// Check root name uniqueness
		for id, n := range s.state.Nodes {
			if n.ParentID == "" && n.Name == node.Name && id != node.ID {
				return fmt.Errorf("root node with name %s already exists", node.Name)
			}
		}
	}

	s.state.Nodes[node.ID] = node
	return nil
}

func (s *Store) UpdateNode(id string, name, description string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	node, ok := s.state.Nodes[id]
	if !ok {
		return fmt.Errorf("node with ID %s not found", id)
	}

	if node.Name != name {
		// Check sibling name uniqueness for new name
		if node.ParentID != "" {
			parent := s.state.Nodes[node.ParentID]
			for _, cid := range parent.ChildrenIDs {
				if cid != id && s.state.Nodes[cid].Name == name {
					return fmt.Errorf("node with name %s already exists in this parent", name)
				}
			}
		} else {
			for nid, n := range s.state.Nodes {
				if nid != id && n.ParentID == "" && n.Name == name {
					return fmt.Errorf("root node with name %s already exists", name)
				}
			}
		}
	}

	node.Name = name
	node.Description = description
	return nil
}

func (s *Store) MoveNode(id string, newParentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	node, ok := s.state.Nodes[id]
	if !ok {
		return fmt.Errorf("node with ID %s not found", id)
	}

	if node.ParentID == newParentID {
		return nil
	}

	// Remove from old parent
	if node.ParentID != "" {
		if parent, ok := s.state.Nodes[node.ParentID]; ok {
			var newChildren []string
			for _, cid := range parent.ChildrenIDs {
				if cid != id {
					newChildren = append(newChildren, cid)
				}
			}
			parent.ChildrenIDs = newChildren
		}
	}

	// Add to new parent
	if newParentID != "" {
		parent, ok := s.state.Nodes[newParentID]
		if !ok {
			return fmt.Errorf("new parent node with ID %s not found", newParentID)
		}
		parent.ChildrenIDs = append(parent.ChildrenIDs, id)
	}

	node.ParentID = newParentID
	return nil
}

func (s *Store) DeleteNode(id string, recursive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	node, ok := s.state.Nodes[id]
	if !ok {
		return fmt.Errorf("node with ID %s not found", id)
	}

	parentID := node.ParentID

	if recursive {
		// Remove from parent's children list
		if parentID != "" {
			if parent, ok := s.state.Nodes[parentID]; ok {
				var newChildren []string
				for _, cid := range parent.ChildrenIDs {
					if cid != id {
						newChildren = append(newChildren, cid)
					}
				}
				parent.ChildrenIDs = newChildren
			}
		}

		// Recursively delete children
		var deleteRecursive func(string)
		deleteRecursive = func(nid string) {
			if n, ok := s.state.Nodes[nid]; ok {
				for _, cid := range n.ChildrenIDs {
					deleteRecursive(cid)
				}
				delete(s.state.Nodes, nid)
			}
		}
		deleteRecursive(id)
	} else {
		// Move children to parent
		for _, cid := range node.ChildrenIDs {
			if child, ok := s.state.Nodes[cid]; ok {
				child.ParentID = parentID
				if parentID != "" {
					if parent, ok := s.state.Nodes[parentID]; ok {
						parent.ChildrenIDs = append(parent.ChildrenIDs, cid)
					}
				}
			}
		}

		// Remove from parent's children list and add moved children
		if parentID != "" {
			if parent, ok := s.state.Nodes[parentID]; ok {
				var newChildren []string
				for _, cid := range parent.ChildrenIDs {
					if cid != id {
						newChildren = append(newChildren, cid)
					}
				}
				parent.ChildrenIDs = newChildren
			}
		}

		delete(s.state.Nodes, id)
	}

	return nil
}
