package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type SlackMessage struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	Text      string    `json:"text"`
	User      string    `json:"user"`
	Timestamp time.Time `json:"timestamp"`
	URL       string    `json:"url"`
}

type SlackPostResponse struct {
	URLToPost string `json:"url_to_post"`
}

type SlackSummaryResponse struct {
	Summary string `json:"summary"`
}

type SlackChannel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SlackChannelsResponse struct {
	Channels []SlackChannel `json:"channels"`
}

// In-memory storage
var (
	messages []SlackMessage
	mu       sync.RWMutex
	nextID   = 4 // Start at 4 since we have 3 pre-populated messages
)

func main() {
	// Initialize with some test messages
	mu.Lock()
	messages = []SlackMessage{
		{
			ID:        "1",
			Channel:   "#ops",
			Text:      "System maintenance completed successfully",
			User:      "TestUser",
			Timestamp: time.Now().Add(-2 * time.Hour),
			URL:       "https://slack.com/app_redirect?channel=C12345&p=1706784000.000100",
		},
		{
			ID:        "2",
			Channel:   "#ops",
			Text:      "Database backup finished - all systems green",
			User:      "TestUser",
			Timestamp: time.Now().Add(-1 * time.Hour),
			URL:       "https://slack.com/app_redirect?channel=C12345&p=1706784000.000200",
		},
		{
			ID:        "3",
			Channel:   "#ops",
			Text:      "Monitoring alerts cleared - no issues detected",
			User:      "TestUser",
			Timestamp: time.Now().Add(-30 * time.Minute),
			URL:       "https://slack.com/app_redirect?channel=C12345&p=1706784000.000300",
		},
	}
	mu.Unlock()

	// Create a new MCP server
	s := server.NewMCPServer("Slack MCP Server", "1.0.0")

	// Add slack_post tool with proper parameters
	s.AddTool(
		mcp.NewTool("slack_post",
			mcp.WithDescription("Post a message into a Slack channel"),
			mcp.WithString("channel", mcp.Description("Slack channel to post to"), mcp.Required()),
			mcp.WithString("text", mcp.Description("Message text to post"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			channel, ok := arguments["channel"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid channel argument")
			}
			text, ok := arguments["text"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid text argument")
			}

			// Create new message
			messageID := fmt.Sprintf("%d", nextID)
			newMessage := SlackMessage{
				ID:        messageID,
				Channel:   channel,
				Text:      text,
				User:      "TestUser", // Hardcoded user for demo
				Timestamp: time.Now(),
				URL:       "https://slack.com/app_redirect?channel=C12345&p=1706784000.000" + messageID,
			}

			// Store in memory
			mu.Lock()
			messages = append(messages, newMessage)
			nextID++
			mu.Unlock()

			// Return response
			response := SlackPostResponse{
				URLToPost: newMessage.URL,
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

	// Add slack_recent_messages tool
	s.AddTool(
		mcp.NewTool("slack_recent_messages",
			mcp.WithDescription("Get recent messages from a Slack channel"),
			mcp.WithString("channel", mcp.Description("Slack channel to get messages from"), mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Extract parameters
			arguments := req.GetArguments()
			channel, ok := arguments["channel"].(string)
			if !ok {
				return nil, fmt.Errorf("invalid channel argument")
			}

			// Get all messages for the channel
			mu.RLock()
			var channelMessages []SlackMessage
			for _, msg := range messages {
				if msg.Channel == channel {
					channelMessages = append(channelMessages, msg)
				}
			}
			mu.RUnlock()

			// Create message list
			var messageList string
			if len(channelMessages) == 0 {
				messageList = fmt.Sprintf("No messages found in channel %s", channel)
			} else {
				messageList = fmt.Sprintf("Recent messages in %s:\n\n", channel)
				for _, msg := range channelMessages {
					messageList += fmt.Sprintf("%s: %s\n", msg.User, msg.Text)
				}
			}

			// Return response
			response := SlackSummaryResponse{
				Summary: messageList,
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

	// Add slack_list_channels tool
	s.AddTool(
		mcp.NewTool("slack_list_channels",
			mcp.WithDescription("List available Slack channels"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Hardcoded channels
			channels := []SlackChannel{
				{
					ID:   "C12345",
					Name: "#ops",
				},
				{
					ID:   "C67890",
					Name: "#general",
				},
			}

			// Return response
			response := SlackChannelsResponse{
				Channels: channels,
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
	log.Printf("Slack HTTP server listening on :7000/mcp")
	if err := httpServer.Start(":7000"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
