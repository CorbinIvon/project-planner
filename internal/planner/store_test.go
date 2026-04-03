package planner

import (
	"os"
	"testing"
)

func TestStore_AddNode(t *testing.T) {
	tempFile := "test_data_add.json"
	defer os.Remove(tempFile)

	store, err := NewStore(tempFile)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	root := &Node{Name: "Root"}
	if err := store.AddNode(root); err != nil {
		t.Fatalf("failed to add root: %v", err)
	}

	child := &Node{Name: "Child", ParentID: root.ID}
	if err := store.AddNode(child); err != nil {
		t.Fatalf("failed to add child: %v", err)
	}

	state := store.GetState()
	if len(state.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(state.Nodes))
	}

	if len(state.Nodes[root.ID].ChildrenIDs) != 1 || state.Nodes[root.ID].ChildrenIDs[0] != child.ID {
		t.Errorf("root children not updated correctly")
	}
}

func TestStore_DuplicateName(t *testing.T) {
	tempFile := "test_data_dup.json"
	defer os.Remove(tempFile)
	store, _ := NewStore(tempFile)

	store.AddNode(&Node{Name: "Root"})
	err := store.AddNode(&Node{Name: "Root"})
	if err == nil {
		t.Errorf("should have failed to add duplicate root name")
	}

	root, _ := store.GetNode(resolveName(store, "", "Root"))
	store.AddNode(&Node{Name: "Child", ParentID: root.ID})
	err = store.AddNode(&Node{Name: "Child", ParentID: root.ID})
	if err == nil {
		t.Errorf("should have failed to add duplicate child name")
	}
}

func resolveName(s *Store, parentID, name string) string {
	state := s.GetState()
	for id, n := range state.Nodes {
		if n.ParentID == parentID && n.Name == name {
			return id
		}
	}
	return ""
}

func TestStore_UpdateNode(t *testing.T) {
	tempFile := "test_data_update.json"
	defer os.Remove(tempFile)
	store, _ := NewStore(tempFile)
	n1 := &Node{Name: "Old Name"}
	store.AddNode(n1)

	if err := store.UpdateNode(n1.ID, "New Name", "New Desc"); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	node, _ := store.GetNode(n1.ID)
	if node.Name != "New Name" || node.Description != "New Desc" {
		t.Errorf("update failed")
	}
}

func TestStore_MoveNode(t *testing.T) {
	tempFile := "test_data_move.json"
	defer os.Remove(tempFile)
	store, _ := NewStore(tempFile)
	p1 := &Node{Name: "Parent 1"}
	p2 := &Node{Name: "Parent 2"}
	c1 := &Node{Name: "Child 1", ParentID: ""} // initially root
	store.AddNode(p1)
	store.AddNode(p2)
	store.AddNode(c1)

	if err := store.MoveNode(c1.ID, p2.ID); err != nil {
		t.Fatalf("failed to move: %v", err)
	}

	node, _ := store.GetNode(c1.ID)
	if node.ParentID != p2.ID {
		t.Errorf("move failed: parent ID not updated")
	}
}

func TestStore_DeleteNodeNonRecursive(t *testing.T) {
	tempFile := "test_data_delete_nr.json"
	defer os.Remove(tempFile)
	store, _ := NewStore(tempFile)
	root := &Node{Name: "Root"}
	store.AddNode(root)
	middle := &Node{Name: "Middle", ParentID: root.ID}
	store.AddNode(middle)
	leaf := &Node{Name: "Leaf", ParentID: middle.ID}
	store.AddNode(leaf)

	if err := store.DeleteNode(middle.ID, false); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	if _, ok := store.GetNode(middle.ID); ok {
		t.Errorf("middle should be deleted")
	}

	leafUpdated, _ := store.GetNode(leaf.ID)
	if leafUpdated.ParentID != root.ID {
		t.Errorf("leaf should be reparented to root, got %s", leafUpdated.ParentID)
	}
}

func TestStore_DeleteNodeRecursive(t *testing.T) {
	tempFile := "test_data_delete_r.json"
	defer os.Remove(tempFile)
	store, _ := NewStore(tempFile)
	root := &Node{Name: "Root"}
	store.AddNode(root)
	middle := &Node{Name: "Middle", ParentID: root.ID}
	store.AddNode(middle)
	leaf := &Node{Name: "Leaf", ParentID: middle.ID}
	store.AddNode(leaf)

	if err := store.DeleteNode(middle.ID, true); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	if _, ok := store.GetNode(middle.ID); ok {
		t.Errorf("middle should be deleted")
	}
	if _, ok := store.GetNode(leaf.ID); ok {
		t.Errorf("leaf should be deleted (recursive)")
	}
}
