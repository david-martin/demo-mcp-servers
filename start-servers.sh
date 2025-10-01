#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Array to store process IDs
PIDS=()

# Function to cleanup processes on exit
cleanup() {
    echo -e "\n${YELLOW}Shutting down servers...${NC}"
    for pid in "${PIDS[@]}"; do
        if kill -0 "$pid" 2>/dev/null; then
            echo -e "${YELLOW}Stopping process $pid${NC}"
            kill "$pid"
        fi
    done
    
    # Wait a bit for graceful shutdown
    sleep 2
    
    # Force kill if still running
    for pid in "${PIDS[@]}"; do
        if kill -0 "$pid" 2>/dev/null; then
            echo -e "${RED}Force killing process $pid${NC}"
            kill -9 "$pid" 2>/dev/null
        fi
    done
    
    echo -e "${GREEN}All servers stopped.${NC}"
    exit 0
}

# Set up signal handlers
trap cleanup SIGINT SIGTERM

echo -e "${BLUE}Starting MCP Servers...${NC}"
echo -e "${BLUE}Press Ctrl+C to stop all servers${NC}"
echo ""

# Get the directory where the script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Start Slack server
echo -e "${GREEN}Starting Slack server...${NC}"
(cd "$SCRIPT_DIR/slack" && go run main.go) &
PIDS+=($!)

# Start ServiceNow server
echo -e "${GREEN}Starting ServiceNow server...${NC}"
(cd "$SCRIPT_DIR/servicenow" && go run main.go) &
PIDS+=($!)

# Start Jira server
echo -e "${GREEN}Starting Jira server...${NC}"
(cd "$SCRIPT_DIR/jira" && go run main.go) &
PIDS+=($!)

# Start StatusPage server
echo -e "${GREEN}Starting StatusPage server...${NC}"
(cd "$SCRIPT_DIR/statuspage" && go run main.go) &
PIDS+=($!)

echo ""
echo -e "${GREEN}All servers started!${NC}"
echo -e "${BLUE}Server PIDs: ${PIDS[*]}${NC}"
echo ""

# Wait for all background processes
wait
