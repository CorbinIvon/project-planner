#!/bin/bash

# Exit on error
set -e

echo "Building plannerd (daemon)..."
go build -o plannerd cmd/plannerd/main.go

echo "Building planner (CLI)..."
go build -o planner cmd/planner/main.go

echo "Build complete! You can now run ./plannerd and ./planner."
