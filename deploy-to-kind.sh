#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Building and deploying MCP servers to kind cluster...${NC}"

# Array of servers
servers=("slack" "servicenow" "jira" "statuspage")

# Build and load images for each server
for server in "${servers[@]}"; do
    echo -e "${YELLOW}Building ${server} server...${NC}"
    
    # Build Docker image
    docker build -t "quay.io/dmartin/${server}-demo-mcp-server:latest" "./${server}/"
    if [ $? -ne 0 ]; then
        echo -e "${RED}Failed to build ${server} image${NC}"
        exit 1
    fi
    
    # Load image into kind cluster
    kind load docker-image "quay.io/dmartin/${server}-demo-mcp-server:latest"
    if [ $? -ne 0 ]; then
        echo -e "${RED}Failed to load ${server} image into kind cluster${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✓ ${server} image built and loaded${NC}"
done

echo -e "${BLUE}Applying Kubernetes resources...${NC}"

# Apply Kubernetes manifests for each server
for server in "${servers[@]}"; do
    echo -e "${YELLOW}Deploying ${server} server...${NC}"
    
    if [ -f "./${server}/k8s.yaml" ]; then
        kubectl apply -f "./${server}/k8s.yaml"
        if [ $? -ne 0 ]; then
            echo -e "${RED}Failed to apply ${server} Kubernetes resources${NC}"
            exit 1
        fi
        echo -e "${GREEN}✓ ${server} server deployed${NC}"
    else
        echo -e "${YELLOW}Warning: No k8s.yaml found for ${server}, skipping...${NC}"
    fi
done

echo -e "${GREEN}All MCP servers deployed successfully!${NC}"
echo -e "${BLUE}Server endpoints:${NC}"
echo -e "  Slack:       http://localhost:7000/mcp"
echo -e "  ServiceNow:  http://localhost:7001/mcp"
echo -e "  Jira:        http://localhost:7002/mcp"
echo -e "  StatusPage:  http://localhost:7003/mcp"
echo -e "${YELLOW}Note: Use 'kubectl port-forward' to access services from localhost${NC}"
