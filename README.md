# JSON-Backed Hierarchical Planner

A client-server hierarchical planner that stores data in a flat adjacency list within a single JSON file. It is designed with a strictly path-based interface similar to the `pass` utility.

## Architecture

*   **Persistence Layer:** `~/.tui-planner/data.json`
*   **Server Daemon (`plannerd`):** A background process that manages state in memory and handles IPC via Unix Domain Sockets (`~/.tui-planner/planner.sock`).
*   **CLI Client (`planner`):** A terminal-based interface for interacting with the planner using human-readable paths.

## Setup

1.  **Build the project:**
    ```bash
    ./build.sh
    ```

2.  **Start the daemon:**
    ```bash
    ./plannerd &
    ```

3.  **Enable Bash Completion (Optional):**
    To enable `<TAB>` completion for commands and node paths:
    ```bash
    source planner-completion.bash
    ```
    *Tip: Add this to your `~/.bashrc` to make it permanent.*

## CLI Usage

The CLI follows a flag-first approach. If flags are provided, the command runs non-interactively. If flags for required fields (like name or description) are missing, the CLI will prompt for them.

### View the tree:
```bash
./planner
# or
./planner tree
```

### Add a node:
```bash
# Non-interactive
./planner add -p "Project Alpha" -n "Task 1" -d "Description"

# Interactive (prompts for missing fields)
./planner add "Project Alpha/Task 1"
```

### Edit a node:
```bash
# Non-interactive
./planner edit -n "New Name" -d "New Description" "Project Alpha/Task 1"

# Interactive
./planner edit "Project Alpha/Task 1"
```

### Move a node:
```bash
# Non-interactive
./planner move -p "Project Beta" "Project Alpha/Task 1"

# Interactive
./planner move "Project Alpha/Task 1"
```

### Show node details:
```bash
./planner show "Project Alpha/Task 1"
```

### Delete a node:
```bash
./planner delete "Task 1"        # Moves children up to parent
./planner delete -r "Task 1"     # Recursive delete
```

## Path Resolution

Commands use **Paths** (e.g., `Project Alpha/Task 1`). Paths are resolved by matching names at each level. Sibling nodes must have unique names.

## Data Schema

The data is stored as a flat hash map with internal unique IDs:

```json
{
  "metadata": {
    "version": "1.0",
    "last_flushed": "2026-04-01T16:43:48Z"
  },
  "nodes": {
    "a1b2c3d4": {
      "id": "a1b2c3d4",
      "name": "Project Alpha",
      "description": "",
      "parent_id": "",
      "children_ids": ["e5f6g7h8"]
    }
  }
}
```
