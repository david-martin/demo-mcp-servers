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

type Issue struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Assignee    string `json:"assignee"`
	URL         string `json:"url"`
}

type IssueCreateResponse struct {
	IssueID string `json:"issue_id"`
	URL     string `json:"url"`
}

type IssueListResponse struct {
	Issues []Issue `json:"issues"`
}

type IssueUpdateResponse struct {
	IssueID string `json:"issue_id"`
	URL     string `json:"url"`
}

// In-memory storage
var (
	issues []Issue
	mu     sync.RWMutex
	nextID = 2 // Start at 2 since we have 1 pre-populated issue
)

func main() {
	// Initialize with one test issue
	mu.Lock()
	issues = []Issue{
		{
			ID:          "JIRA-1001",
			Type:        "Epic",
			Summary:     "Database Migration to PostgreSQL 15",
			Description: "Migrate the main application database from PostgreSQL 13 to 15 for improved performance and security features",
			Assignee:    "jane.doe",
			URL:         "https://jira.example.com/browse/JIRA-1001",
		},
	}
	mu.Unlock()

	// Create a new MCP server
	s := server.NewMCPServer("Jira MCP Server", "1.0.0")

	// Add issue_create tool with separate parameters
	s.AddTool(
		mcp.NewTool("issue_create",
			mcp.WithDescription("Create a Jira issue (Epic, Task, Sub-task)"),
			mcp.WithString("type", mcp.Description("Issue type (Epic, Task, Sub-task)"), mcp.Required()),
			mcp.WithString("summary", mcp.Description("Issue summary/title"), mcp.Required()),
			mcp.WithString("description", mcp.Description("Detailed issue description"), mcp.Required()),
			mcp.WithString("assignee", mcp.Description("Assignee username"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			typeParam, ok := arguments["type"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid type argument")
			}
			summary, ok := arguments["summary"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid summary argument")
			}
			description, ok := arguments["description"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid description argument")
			}
			assignee, ok := arguments["assignee"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid assignee argument")
			}

			// Create new issue
			issueIDStr := fmt.Sprintf("JIRA-%d", 1000+nextID)
			newIssue := Issue{
				ID:          issueIDStr,
				Type:        typeParam,
				Summary:     summary,
				Description: description,
				Assignee:    assignee,
				URL:         "https://jira.example.com/browse/" + issueIDStr,
			}

			// Store in memory
			mu.Lock()
			issues = append(issues, newIssue)
			nextID++
			mu.Unlock()

			// Return response
			response := IssueCreateResponse{
				IssueID: issueIDStr,
				URL:     "https://jira.example.com/browse/" + issueIDStr,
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

	// Add issue_update tool
	s.AddTool(
		mcp.NewTool("issue_update",
			mcp.WithDescription("Update an existing Jira issue"),
			mcp.WithString("issue_id", mcp.Description("JIRA issue ID to update"), mcp.Required()),
			mcp.WithString("type", mcp.Description("Issue type (Epic, Task, Sub-task)"), mcp.Required()),
			mcp.WithString("summary", mcp.Description("Issue summary/title"), mcp.Required()),
			mcp.WithString("description", mcp.Description("Detailed issue description"), mcp.Required()),
			mcp.WithString("assignee", mcp.Description("Assignee username"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			issueID, ok := arguments["issue_id"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid issue_id argument")
			}
			typeParam, ok := arguments["type"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid type argument")
			}
			summary, ok := arguments["summary"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid summary argument")
			}
			description, ok := arguments["description"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid description argument")
			}
			assignee, ok := arguments["assignee"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid assignee argument")
			}

			// Find and update issue
			mu.Lock()
			found := false
			for i, issue := range issues {
				if issue.ID == issueID {
					issues[i] = Issue{
						ID:          issueID,
						Type:        typeParam,
						Summary:     summary,
						Description: description,
						Assignee:    assignee,
						URL:         "https://jira.example.com/browse/" + issueID,
					}
					found = true
					break
				}
			}
			mu.Unlock()

			if !found {
				return nil, fmt.Errorf("issue with ID %s not found", issueID)
			}

			// Return response
			response := IssueUpdateResponse{
				IssueID: issueID,
				URL:     "https://jira.example.com/browse/" + issueID,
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

	// Add issue_list tool
	s.AddTool(
		mcp.NewTool("issue_list",
			mcp.WithDescription("List all Jira issues"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Get all issues from memory
			mu.RLock()
			allIssues := make([]Issue, len(issues))
			copy(allIssues, issues)
			mu.RUnlock()

			// Return response
			response := IssueListResponse{
				Issues: allIssues,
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
	log.Printf("Jira HTTP server listening on :7002/mcp")
	if err := httpServer.Start(":7002"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
