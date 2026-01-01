# Hello Agent - Minimal LLM Agent in Go

A minimal demonstration of an LLM agent built with Go and the Anthropic Claude API.

## What is an LLM Agent?

An LLM agent is a program that:
1. Takes a user question or task
2. Calls an LLM (Large Language Model) to reason about it
3. Provides the LLM with tools it can use
4. Executes tools when the LLM requests them
5. Sends tool results back to the LLM
6. Repeats until the task is complete

This creates an autonomous loop where the LLM can "act" by calling tools.

## How This Demo Works

This agent implements a simple calculator tool that adds two numbers. Here's the flow:

```
User asks: "What is 123 plus 456?"
    ↓
Agent sends question to Claude with calculator tool definition
    ↓
Claude responds: "I'll use the calculator tool"
    ↓
Agent executes: calculator(123, 456) = 579
    ↓
Agent sends result back to Claude
    ↓
Claude responds: "The answer is 579"
    ↓
Done!
```

## Key Components

### 1. Tool Definition
```go
var calculatorToolDef = anthropic.ToolUnionParam{
    OfTool: &anthropic.ToolParam{
        Name:        "calculator",
        Description: param.NewOpt("Adds two numbers together. Use this when you need to perform addition."),
        InputSchema: anthropic.ToolInputSchemaParam{
            Type: constant.Object("object"),
            Properties: map[string]interface{}{
                "a": map[string]interface{}{
                    "type":        "number",
                    "description": "First number",
                },
                "b": map[string]interface{}{
                    "type":        "number",
                    "description": "Second number",
                },
            },
            Required: []string{"a", "b"},
        },
    },
}
```
This tells Claude what tools are available and how to use them.

### 2. Tool Implementation
```go
func calculatorTool(a, b float64) float64 {
    return a + b
}
```
The actual function that executes when Claude requests the tool.

### 3. Agent Loop
The main loop:
- Sends messages to Claude with available tools
- Checks if Claude wants to use a tool (content type `"tool_use"`)
- Executes the tool and adds the result to message history
- Continues until Claude responds with text only (no more tool use)

### 4. Message History
The agent maintains a conversation history with alternating user and assistant messages. This is how Claude knows what has happened so far.

## Setup

1. Install Go 1.21 or higher

2. Set your Anthropic API key:
```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

3. Install dependencies:
```bash
go mod download
```

4. Run the agent:
```bash
go run main.go
```

## Expected Output

```
User: What is 123 plus 456?

Stop reason: tool_use
Tool Use: calculator (ID: toolu_xxx)
  Input: a=123, b=456
  Result: 579

Stop reason: end_turn
Assistant: The answer is 579

Agent completed!
```

## Extending This Agent

To add more capabilities:

1. **Add more tools**: Define new tool functions and their schemas
2. **Complex tools**: Tools can read files, call APIs, run code, etc.
3. **Better error handling**: Handle tool failures gracefully
4. **Streaming**: Use the streaming API for real-time responses
5. **Multi-turn conversations**: Let users ask follow-up questions

## Why Go?

Go is excellent for building agents:
- Fast compilation and execution
- Great concurrency support for parallel tool execution
- Strong typing helps catch errors
- Simple deployment (single binary)

## Learn More

- [Anthropic Claude API Documentation](https://docs.anthropic.com/)
- [Tool Use Guide](https://docs.anthropic.com/en/docs/build-with-claude/tool-use)
- [anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go)
