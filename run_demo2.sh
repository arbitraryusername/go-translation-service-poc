#!/bin/bash

# Run Demo 2 - Advanced Go Concepts
# This script runs the demo2.go file which demonstrates logging and channels

echo "Running Translation Service Demo 2..."
echo "This demo covers:"
echo "1. Structured Logging with Logrus"
echo "2. Go Channels and Concurrency"
echo ""

# Check if go.mod exists
if [ ! -f "go.mod" ]; then
    echo "Error: go.mod not found. Please run 'go mod init translation-service' first"
    exit 1
fi

# Install dependencies
echo "Installing dependencies..."
go mod tidy

# Run the demo
echo "Starting demo..."
go run demo2.go
