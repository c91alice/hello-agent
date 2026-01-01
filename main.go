package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

// Calculator tool that adds two numbers
func calculatorTool(a, b float64) float64 {
	return a + b
}

// Tool definition for the LLM
var calculatorToolDef = anthropic.ToolUnionParam{
	OfTool: &anthropic.ToolParam{
		Name:        "calculator",
		Description: param.NewOpt("Adds two numbers together. Use this when you need to perform addition."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Type: constant.Object("object"),
			Properties: map[string]any{
				"a": map[string]any{
					"type":        "number",
					"description": "First number",
				},
				"b": map[string]any{
					"type":        "number",
					"description": "Second number",
				},
			},
			Required: []string{"a", "b"},
		},
	},
}

func main() {
	// Get API key from environment
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is required")
	}

	// Create client
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	ctx := context.Background()

	// Initial user question
	userQuestion := "What is 123 plus 456?"
	fmt.Printf("User: %s\n\n", userQuestion)

	// Initialize message history
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(userQuestion)),
	}

	// Agent loop
	for {
		// Call Claude API with tools
		response, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeSonnet4_5_20250929,
			MaxTokens: 1024,
			Messages:  messages,
			Tools:     []anthropic.ToolUnionParam{calculatorToolDef},
		})
		if err != nil {
			log.Fatalf("API error: %v", err)
		}

		// Check stop reason
		fmt.Printf("Stop reason: %s\n", response.StopReason)

		// Process response content
		var toolUseFound bool
		for _, block := range response.Content {
			switch block.Type {
			case "text":
				// Regular text response
				fmt.Printf("Assistant: %s\n", block.Text)

			case "tool_use":
				// Tool use request from the LLM
				toolUseFound = true
				fmt.Printf("Tool Use: %s (ID: %s)\n", block.Name, block.ID)

				// Parse tool input
				var input struct {
					A float64 `json:"a"`
					B float64 `json:"b"`
				}
				inputJSON, _ := json.Marshal(block.Input)
				if err := json.Unmarshal(inputJSON, &input); err != nil {
					log.Fatalf("Failed to parse tool input: %v", err)
				}

				fmt.Printf("  Input: a=%v, b=%v\n", input.A, input.B)

				// Execute the tool
				result := calculatorTool(input.A, input.B)
				fmt.Printf("  Result: %v\n\n", result)

				// Add assistant message with tool use to history
				var contentBlocks []anthropic.ContentBlockParamUnion
				for _, c := range response.Content {
					switch c.Type {
					case "text":
						contentBlocks = append(contentBlocks, anthropic.NewTextBlock(c.Text))
					case "tool_use":
						contentBlocks = append(contentBlocks, anthropic.NewToolUseBlock(c.ID, c.Input, c.Name))
					}
				}
				messages = append(messages, anthropic.NewAssistantMessage(contentBlocks...))

				// Add tool result to history
				messages = append(messages, anthropic.NewUserMessage(
					anthropic.NewToolResultBlock(block.ID, fmt.Sprintf("%v", result), false),
				))
			}
		}

		// If no tool use, we're done
		if !toolUseFound {
			break
		}
	}

	fmt.Println("\nAgent completed!")
}
