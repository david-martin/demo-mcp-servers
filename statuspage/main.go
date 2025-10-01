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

type Maintenance struct {
	ID            string `json:"id"`
	TimestampFrom string `json:"timestamp_from"`
	TimestampTo   string `json:"timestamp_to"`
	Message       string `json:"message"`
	URL           string `json:"url"`
}

type StatusPageScheduleResponse struct {
	MaintenanceID string `json:"maintenance_id"`
	URL           string `json:"url"`
}

type StatusPageUpdateResponse struct {
	MaintenanceID string `json:"maintenance_id"`
	URL           string `json:"url"`
}

type StatusPageListResponse struct {
	Maintenances []Maintenance `json:"maintenances"`
}

// In-memory storage
var (
	maintenances []Maintenance
	mu           sync.RWMutex
	nextID       = 2 // Start at 2 since we have 1 pre-populated maintenance
)

func main() {
	// Initialize with one test maintenance
	mu.Lock()
	maintenances = []Maintenance{
		{
			ID:            "23",
			TimestampFrom: "2025-01-20T02:00:00Z",
			TimestampTo:   "2025-01-20T04:00:00Z",
			Message:       "Scheduled database maintenance for performance optimization",
			URL:           "https://status.example.com/scheduled-maintenance/23",
		},
	}
	mu.Unlock()

	// Create a new MCP server
	s := server.NewMCPServer("StatusPage MCP Server", "1.0.0")

	// Add statuspage_schedule tool with proper parameters
	s.AddTool(
		mcp.NewTool("statuspage_schedule",
			mcp.WithDescription("Schedule customer-facing maintenance window"),
			mcp.WithString("timestamp_from", mcp.Description("Start timestamp (ISO 8601)"), mcp.Required()),
			mcp.WithString("timestamp_to", mcp.Description("End timestamp (ISO 8601)"), mcp.Required()),
			mcp.WithString("message", mcp.Description("Maintenance message"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			timestampFrom, ok := arguments["timestamp_from"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid timestamp_from argument")
			}
			timestampTo, ok := arguments["timestamp_to"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid timestamp_to argument")
			}
			message, ok := arguments["message"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid message argument")
			}

			// Create new maintenance
			maintenanceIDStr := fmt.Sprintf("%d", 20+nextID)
			newMaintenance := Maintenance{
				ID:            maintenanceIDStr,
				TimestampFrom: timestampFrom,
				TimestampTo:   timestampTo,
				Message:       message,
				URL:           "https://status.example.com/scheduled-maintenance/" + maintenanceIDStr,
			}

			// Store in memory
			mu.Lock()
			maintenances = append(maintenances, newMaintenance)
			nextID++
			mu.Unlock()

			// Return response
			response := StatusPageScheduleResponse{
				MaintenanceID: maintenanceIDStr,
				URL:           "https://status.example.com/scheduled-maintenance/" + maintenanceIDStr,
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

	// Add statuspage_update_schedule tool with proper parameters
	s.AddTool(
		mcp.NewTool("statuspage_update_schedule",
			mcp.WithDescription("Update an existing maintenance window"),
			mcp.WithString("maintenance_id", mcp.Description("Maintenance ID to update"), mcp.Required()),
			mcp.WithString("timestamp_from", mcp.Description("Start timestamp (ISO 8601)"), mcp.Required()),
			mcp.WithString("timestamp_to", mcp.Description("End timestamp (ISO 8601)"), mcp.Required()),
			mcp.WithString("message", mcp.Description("Updated maintenance message"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			maintenanceID, ok := arguments["maintenance_id"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid maintenance_id argument")
			}
			timestampFrom, ok := arguments["timestamp_from"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid timestamp_from argument")
			}
			timestampTo, ok := arguments["timestamp_to"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid timestamp_to argument")
			}
			message, ok := arguments["message"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid message argument")
			}

			// Find and update maintenance
			mu.Lock()
			found := false
			for i, maintenance := range maintenances {
				if maintenance.ID == maintenanceID {
					maintenances[i] = Maintenance{
						ID:            maintenanceID,
						TimestampFrom: timestampFrom,
						TimestampTo:   timestampTo,
						Message:       message,
						URL:           "https://status.example.com/scheduled-maintenance/" + maintenanceID,
					}
					found = true
					break
				}
			}
			mu.Unlock()

			if !found {
				return nil, fmt.Errorf("maintenance with ID %s not found", maintenanceID)
			}

			// Return response
			response := StatusPageUpdateResponse{
				MaintenanceID: maintenanceID,
				URL:           "https://status.example.com/scheduled-maintenance/" + maintenanceID,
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

	// Add statuspage_list tool
	s.AddTool(
		mcp.NewTool("statuspage_list",
			mcp.WithDescription("List all upcoming StatusPage maintenance schedules"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Get all maintenances from memory
			mu.RLock()
			allMaintenances := make([]Maintenance, len(maintenances))
			copy(allMaintenances, maintenances)
			mu.RUnlock()

			// Return response
			response := StatusPageListResponse{
				Maintenances: allMaintenances,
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
	log.Printf("StatusPage HTTP server listening on :7003/mcp")
	if err := httpServer.Start(":7003"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
