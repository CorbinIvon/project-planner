# JSON-Backed Hierarchical Planner - Gemini Context

This project follows a client-server architecture with a JSON persistence layer.

## Architectural Mandates

1.  **Flat Data Structure:** The tree MUST be stored as a flat hash map (adjacency list) in JSON to ensure O(1) lookups and updates. Recursive parsing is only for visual rendering.
2.  **Server-Side State:** The server daemon (`plannerd`) is the absolute source of truth while running. All mutations MUST go through it.
3.  **Atomic Writes:** Persistence to disk MUST use atomic writes (write to `.tmp`, then `mv`) to prevent corruption.
4.  **Unix Domain Sockets:** IPC MUST use Unix Domain Sockets for local Linux communication.

## Tech Stack

*   **Language:** Go
*   **IPC:** HTTP over Unix Domain Sockets
*   **Persistence:** JSON

## Directory Structure

*   `cmd/planner`: CLI source
*   `cmd/plannerd`: Server source
*   `internal/planner`: Shared logic, models, and server implementation
