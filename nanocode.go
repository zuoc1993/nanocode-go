package main

import (
	"fmt"
)

// Constants
const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

// Message represents a conversation message
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall represents a tool invocation from the assistant
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction contains the tool name and arguments
type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool represents a callable tool
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]interface{}
	Handler     func(map[string]interface{}) (string, bool)
}

// ToolRegistry maps tool names to Tool definitions
var Tools = map[string]Tool{}

// ToolSchemas returns OpenRouter-compatible tool definitions
func getToolSchemas() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "read",
				"description": "Read file contents with line numbers. Returns error if file doesn't exist.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]string{
							"type":        "string",
							"description": "Absolute path to the file",
						},
						"offset": map[string]interface{}{
							"type":        "integer",
							"description": "Line number to start from (0-indexed)",
							"default":     0,
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of lines to read",
							"default":     100,
						},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "write",
				"description": "Write content to a file. Creates file if it doesn't exist, overwrites if it does.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]string{
							"type":        "string",
							"description": "Absolute path to the file",
						},
						"content": map[string]string{
							"type":        "string",
							"description": "Content to write to the file",
						},
					},
					"required": []string{"path", "content"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "edit",
				"description": "Replace a string in a file. The old string must appear exactly once unless all=true.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]string{
							"type":        "string",
							"description": "Absolute path to the file",
						},
						"old": map[string]string{
							"type":        "string",
							"description": "Exact string to replace (must be unique unless all=true)",
						},
						"new": map[string]string{
							"type":        "string",
							"description": "Replacement string",
						},
						"all": map[string]interface{}{
							"type":        "boolean",
							"description": "Replace all occurrences instead of requiring unique match",
							"default":     false,
						},
					},
					"required": []string{"path", "old", "new"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "glob",
				"description": "Find files matching a glob pattern. Results sorted by modification time (newest first).",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pattern": map[string]string{
							"type":        "string",
							"description": "Glob pattern like '**/*.go' or 'src/*.txt'",
						},
					},
					"required": []string{"pattern"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "grep",
				"description": "Search files for regex pattern. Returns matching lines with file:line format.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pattern": map[string]string{
							"type":        "string",
							"description": "Regex pattern to search for",
						},
						"path": map[string]string{
							"type":        "string",
							"description": "File path or glob pattern to search in",
						},
					},
					"required": []string{"pattern", "path"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "bash",
				"description": "Execute a shell command. Returns stdout/stderr combined. Use with caution.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"cmd": map[string]string{
							"type":        "string",
							"description": "Shell command to execute",
						},
					},
					"required": []string{"cmd"},
				},
			},
		},
	}
}

func main() {
	fmt.Println("nanocode-go initialized")
}
