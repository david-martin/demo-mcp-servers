package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Change struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Window string `json:"window"`
	Risk   string `json:"risk"`
	Plan   string `json:"plan"`
	URL    string `json:"url"`
}

type ChangeCreateResponse struct {
	ChangeID string `json:"change_id"`
	URL      string `json:"url"`
}

type ChangeListResponse struct {
	Changes []Change `json:"changes"`
}

type ChangeUpdateResponse struct {
	ChangeID string `json:"change_id"`
	URL      string `json:"url"`
}

// In-memory storage
var (
	changes []Change
	mu      sync.RWMutex
	nextID  = 2 // Start at 2 since we have 1 pre-populated change
)

func main() {
	// Initialize with one test change
	mu.Lock()
	changes = []Change{
		{
			ID:     "CHG0001001",
			Title:  "Database Security Patch Deployment",
			Window: "2025-01-15T02:00:00Z–2025-01-15T04:00:00Z",
			Risk:   "Medium",
			Plan:   "Apply security patches to production database servers during maintenance window",
			URL:    "https://servicenow.example.com/change/CHG0001001",
		},
	}
	mu.Unlock()

	// Create a new MCP server
	s := server.NewMCPServer("ServiceNow MCP Server", "1.0.0")

	// Add change_create tool with separate parameters
	s.AddTool(
		mcp.NewTool("change_create",
			mcp.WithDescription("Create a ServiceNow Change (CR)"),
			mcp.WithString("title", mcp.Description("Change request title"), mcp.Required()),
			mcp.WithString("window", mcp.Description("Maintenance window (ISO 8601 format)"), mcp.Required()),
			mcp.WithString("risk", mcp.Description("Risk level (Low, Medium, High)"), mcp.Required()),
			mcp.WithString("plan", mcp.Description("Detailed implementation plan"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			title, ok := arguments["title"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid title argument")
			}
			window, ok := arguments["window"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid window argument")
			}
			risk, ok := arguments["risk"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid risk argument")
			}
			plan, ok := arguments["plan"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid plan argument")
			}

			// Create new change
			changeIDStr := fmt.Sprintf("CHG000%d", 1000+nextID)
			newChange := Change{
				ID:     changeIDStr,
				Title:  title,
				Window: window,
				Risk:   risk,
				Plan:   plan,
				URL:    "https://servicenow.example.com/change/" + changeIDStr,
			}

			// Store in memory
			mu.Lock()
			changes = append(changes, newChange)
			nextID++
			mu.Unlock()

			// Return response
			response := ChangeCreateResponse{
				ChangeID: changeIDStr,
				URL:      "https://servicenow.example.com/change/" + changeIDStr,
			}

			responseJSON, err := json.Marshal(response)
			if err != nil {
				return nil, err
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{
						Type: "text",
						Text: string(responseJSON),
					},
				},
			}, nil
		},
	)

	// Add change_update tool
	s.AddTool(
		mcp.NewTool("change_update",
			mcp.WithDescription("Update an existing ServiceNow Change"),
			mcp.WithString("change_id", mcp.Description("ServiceNow Change ID to update"), mcp.Required()),
			mcp.WithString("title", mcp.Description("Change request title"), mcp.Required()),
			mcp.WithString("window", mcp.Description("Maintenance window (ISO 8601 format)"), mcp.Required()),
			mcp.WithString("risk", mcp.Description("Risk level (Low, Medium, High)"), mcp.Required()),
			mcp.WithString("plan", mcp.Description("Detailed implementation plan"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			changeID, ok := arguments["change_id"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid change_id argument")
			}
			title, ok := arguments["title"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid title argument")
			}
			window, ok := arguments["window"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid window argument")
			}
			risk, ok := arguments["risk"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid risk argument")
			}
			plan, ok := arguments["plan"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid plan argument")
			}

			// Find and update change
			mu.Lock()
			found := false
			for i, change := range changes {
				if change.ID == changeID {
					changes[i] = Change{
						ID:     changeID,
						Title:  title,
						Window: window,
						Risk:   risk,
						Plan:   plan,
						URL:    "https://servicenow.example.com/change/" + changeID,
					}
					found = true
					break
				}
			}
			mu.Unlock()

			if !found {
				return nil, fmt.Errorf("change with ID %s not found", changeID)
			}

			// Return response
			response := ChangeUpdateResponse{
				ChangeID: changeID,
				URL:      "https://servicenow.example.com/change/" + changeID,
			}

			responseJSON, err := json.Marshal(response)
			if err != nil {
				return nil, err
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{
						Type: "text",
						Text: string(responseJSON),
					},
				},
			}, nil
		},
	)

	// Add change_list tool
	s.AddTool(
		mcp.NewTool("change_list",
			mcp.WithDescription("List all ServiceNow Changes"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Get all changes from memory
			mu.RLock()
			allChanges := make([]Change, len(changes))
			copy(allChanges, changes)
			mu.RUnlock()

			// Return response
			response := ChangeListResponse{
				Changes: allChanges,
			}

			responseJSON, err := json.Marshal(response)
			if err != nil {
				return nil, err
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{
						Type: "text",
						Text: string(responseJSON),
					},
				},
			}, nil
		},
	)

	// Start the server on HTTP
	httpServer := server.NewStreamableHTTPServer(s)
	log.Printf("ServiceNow HTTP server listening on :7001/mcp")
	if err := httpServer.Start(":7001"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
