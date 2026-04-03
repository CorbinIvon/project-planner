package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/user/tui-planner/internal/planner"
)

func main() {
	home, _ := os.UserHomeDir()
	appDir := filepath.Join(home, ".tui-planner")
	socketPath := filepath.Join(appDir, "planner.sock")

	httpClient := &http.Client{
		Transport: &http.Transport{
			DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", socketPath)
			},
		},
	}

	if len(os.Args) < 2 {
		showTree(httpClient)
		return
	}

	switch os.Args[1] {
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		parentPath := addCmd.String("p", "", "Parent Path")
		name := addCmd.String("n", "", "Name")
		desc := addCmd.String("d", "", "Description")
		addCmd.Parse(os.Args[2:])

		finalName := *name
		fullPath := ""
		if addCmd.NArg() > 0 {
			fullPath = strings.Trim(addCmd.Arg(0), "/")
			parts := strings.Split(fullPath, "/")
			finalName = parts[len(parts)-1]
		}

		if finalName == "" {
			finalName = prompt("Name: ")
		}

		finalDesc := *desc
		if finalDesc == "" && !isFlagSet(addCmd, "d") {
			finalDesc = prompt("Description: ")
		}

		// Resolve or ensure parent path
		parentID := ""
		if *parentPath != "" {
			parentID = resolvePath(httpClient, *parentPath)
		} else if fullPath != "" {
			parts := strings.Split(fullPath, "/")
			if len(parts) > 1 {
				parentID = ensurePath(httpClient, strings.Join(parts[:len(parts)-1], "/"))
			}
		}

		node := planner.Node{
			Name:        finalName,
			Description: finalDesc,
			ParentID:    parentID,
		}

		data, _ := json.Marshal(node)
		resp, err := httpClient.Post("http://unix/add", "application/json", bytes.NewBuffer(data))
		checkResp(resp, err, "failed to add node")
		fmt.Printf("Added %s\n", finalName)

	case "edit":
		editCmd := flag.NewFlagSet("edit", flag.ExitOnError)
		newName := editCmd.String("n", "", "New Name")
		newDesc := editCmd.String("d", "", "New Description")
		editCmd.Parse(os.Args[2:])

		if editCmd.NArg() < 1 {
			log.Fatal("Usage: planner edit [-n name] [-d desc] <NODE_PATH>")
		}
		path := editCmd.Arg(0)
		id := resolvePath(httpClient, path)
		node := getNode(httpClient, id)

		finalName := *newName
		if finalName == "" && !isFlagSet(editCmd, "n") {
			finalName = prompt(fmt.Sprintf("Name [%s]: ", node.Name))
			if finalName == "" {
				finalName = node.Name
			}
		}

		finalDesc := *newDesc
		if finalDesc == "" && !isFlagSet(editCmd, "d") {
			finalDesc = prompt(fmt.Sprintf("Description [%s]: ", node.Description))
			if finalDesc == "" {
				finalDesc = node.Description
			}
		}

		node.Name = finalName
		node.Description = finalDesc

		data, _ := json.Marshal(node)
		resp, err := httpClient.Post("http://unix/update", "application/json", bytes.NewBuffer(data))
		checkResp(resp, err, "failed to update node")
		fmt.Printf("Updated %s\n", node.Name)

	case "move":
		moveCmd := flag.NewFlagSet("move", flag.ExitOnError)
		parentPath := moveCmd.String("p", "", "New Parent Path")
		moveCmd.Parse(os.Args[2:])

		if moveCmd.NArg() < 1 {
			log.Fatal("Usage: planner move [-p new_parent] <NODE_PATH>")
		}
		path := moveCmd.Arg(0)
		id := resolvePath(httpClient, path)

		finalParentPath := *parentPath
		if finalParentPath == "" && !isFlagSet(moveCmd, "p") {
			finalParentPath = prompt("New parent path: ")
		}

		newParentID := ""
		if finalParentPath != "" && finalParentPath != "/" {
			newParentID = resolvePath(httpClient, finalParentPath)
		}

		resp, err := httpClient.Get(fmt.Sprintf("http://unix/move?id=%s&parent_id=%s", id, newParentID))
		checkResp(resp, err, "failed to move node")
		fmt.Printf("Moved %s to %s\n", path, finalParentPath)

	case "delete":
		deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		recursive := deleteCmd.Bool("r", false, "Recursive delete")
		deleteCmd.Parse(os.Args[2:])

		if deleteCmd.NArg() < 1 {
			log.Fatal("Usage: planner delete [-r] <NODE_PATH>")
		}
		path := deleteCmd.Arg(0)
		id := resolvePath(httpClient, path)

		resp, err := httpClient.Get(fmt.Sprintf("http://unix/delete?id=%s&recursive=%t", id, *recursive))
		checkResp(resp, err, "failed to delete node")
		fmt.Printf("Deleted %s\n", path)

	case "show":
		if len(os.Args) < 3 {
			log.Fatal("Usage: planner show <NODE_PATH>")
		}
		id := resolvePath(httpClient, os.Args[2])
		node := getNode(httpClient, id)
		fmt.Printf("Name:        %s\n", node.Name)
		fmt.Printf("Description: %s\n", node.Description)

	case "complete":
		prefix := ""
		if len(os.Args) > 2 {
			prefix = os.Args[2]
		}
		
		resp, err := httpClient.Get("http://unix/state")
		if err != nil {
			os.Exit(0)
		}
		defer resp.Body.Close()
		var state planner.State
		json.NewDecoder(resp.Body).Decode(&state)

		// Split prefix into directory part and partial name part
		lastSlash := strings.LastIndex(prefix, "/")
		dirPath := ""
		partial := prefix
		if lastSlash != -1 {
			dirPath = prefix[:lastSlash]
			partial = prefix[lastSlash+1:]
		}

		var childrenIDs []string
		parentPath := ""
		if dirPath == "" {
			// Root nodes
			for id, node := range state.Nodes {
				if node.ParentID == "" {
					childrenIDs = append(childrenIDs, id)
				}
			}
		} else {
			// Resolve dirPath to get its children
			// We can use a simplified version of resolvePath here
			currentID := ""
			parts := strings.Split(strings.Trim(dirPath, "/"), "/")
			valid := true
			for _, part := range parts {
				found := false
				var searchIDs []string
				if currentID == "" {
					for id, node := range state.Nodes {
						if node.ParentID == "" {
							searchIDs = append(searchIDs, id)
						}
					}
				} else {
					searchIDs = state.Nodes[currentID].ChildrenIDs
				}

				for _, sid := range searchIDs {
					if state.Nodes[sid].Name == part {
						currentID = sid
						found = true
						break
					}
				}
				if !found {
					valid = false
					break
				}
			}

			if valid && currentID != "" {
				childrenIDs = state.Nodes[currentID].ChildrenIDs
				parentPath = dirPath + "/"
			}
		}

		for _, cid := range childrenIDs {
			name := state.Nodes[cid]
			full := parentPath + name.Name
			if strings.HasPrefix(name.Name, partial) {
				// If it has children, add a slash to indicate it's a directory
				if len(name.ChildrenIDs) > 0 {
					fmt.Println(full + "/")
				} else {
					fmt.Println(full)
				}
			}
		}

	case "tree":
		showTree(httpClient)

	default:
		fmt.Println("Usage: planner [add|edit|move|delete|show|tree] [args] [path]")
	}
}

func isFlagSet(f *flag.FlagSet, name string) bool {
	found := false
	f.Visit(func(flag *flag.Flag) {
		if flag.Name == name {
			found = true
		}
	})
	return found
}

func prompt(label string) string {
	fmt.Print(label)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func checkResp(resp *http.Response, err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("%s: %d %s", msg, resp.StatusCode, string(body))
	}
}

func getNode(client *http.Client, id string) *planner.Node {
	resp, err := client.Get("http://unix/node?id=" + id)
	checkResp(resp, err, "failed to get node")
	var node planner.Node
	json.NewDecoder(resp.Body).Decode(&node)
	return &node
}

func resolvePath(client *http.Client, path string) string {
	resp, err := client.Get("http://unix/state")
	checkResp(resp, err, "failed to get state")
	var state planner.State
	json.NewDecoder(resp.Body).Decode(&state)

	parts := strings.Split(strings.Trim(path, "/"), "/")
	currentID := ""

	for _, part := range parts {
		found := false
		var childrenIDs []string
		if currentID == "" {
			for id, node := range state.Nodes {
				if node.ParentID == "" {
					childrenIDs = append(childrenIDs, id)
				}
			}
		} else {
			childrenIDs = state.Nodes[currentID].ChildrenIDs
		}

		for _, cid := range childrenIDs {
			node := state.Nodes[cid]
			if node.Name == part {
				currentID = cid
				found = true
				break
			}
		}

		if !found {
			log.Fatalf("Could not resolve path part: %s", part)
		}
	}

	return currentID
}

func ensurePath(client *http.Client, path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	currentID := ""

	for _, part := range parts {
		// Fetch state at each step because it might have changed
		resp, err := client.Get("http://unix/state")
		checkResp(resp, err, "failed to get state")
		var state planner.State
		json.NewDecoder(resp.Body).Decode(&state)

		found := false
		var childrenIDs []string
		if currentID == "" {
			for id, node := range state.Nodes {
				if node.ParentID == "" {
					childrenIDs = append(childrenIDs, id)
				}
			}
		} else {
			childrenIDs = state.Nodes[currentID].ChildrenIDs
		}

		for _, cid := range childrenIDs {
			if state.Nodes[cid].Name == part {
				currentID = cid
				found = true
				break
			}
		}

		if !found {
			// Create missing intermediate node
			node := planner.Node{
				Name:        part,
				Description: "",
				ParentID:    currentID,
			}
			data, _ := json.Marshal(node)
			resp, err := client.Post("http://unix/add", "application/json", bytes.NewBuffer(data))
			checkResp(resp, err, "failed to ensure path part: "+part)
			
			var createdNode planner.Node
			json.NewDecoder(resp.Body).Decode(&createdNode)
			currentID = createdNode.ID
		}
	}

	return currentID
}

func showTree(client *http.Client) {
	resp, err := client.Get("http://unix/state")
	if err != nil {
		log.Fatalf("Failed to connect to plannerd: %v. Is the daemon running?", err)
	}
	defer resp.Body.Close()

	var state planner.State
	json.NewDecoder(resp.Body).Decode(&state)

	var roots []string
	for id, node := range state.Nodes {
		if node.ParentID == "" {
			roots = append(roots, id)
		} else if _, ok := state.Nodes[node.ParentID]; !ok {
			roots = append(roots, id)
		}
	}

	for i, id := range roots {
		isLast := i == len(roots)-1
		printNode(state.Nodes, id, "", isLast)
	}
}

func printNode(nodes map[string]*planner.Node, id string, indent string, isLast bool) {
	node := nodes[id]
	marker := "├── "
	if isLast {
		marker = "└── "
	}

	fmt.Printf("%s%s%s\n", indent, marker, node.Name)

	newIndent := indent
	if isLast {
		newIndent += "    "
	} else {
		newIndent += "│   "
	}

	for i, cid := range node.ChildrenIDs {
		printNode(nodes, cid, newIndent, i == len(node.ChildrenIDs)-1)
	}
}
