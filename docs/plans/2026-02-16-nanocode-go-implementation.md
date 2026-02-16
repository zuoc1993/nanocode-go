# Nanocode-Go Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go version of nanocode - a minimal agentic coding assistant with OpenRouter API support, featuring 6 tools (read, write, edit, glob, grep, bash) in a single ~250-line file.

**Architecture:** Single-file architecture (`nanocode.go`) following the Python nanocode design with an agentic loop that sends conversation history to OpenRouter API, receives tool use requests, executes them locally, and returns results until the AI provides a final text response.

**Tech Stack:** Go 1.25.2, zero external dependencies (stdlib only: `net/http`, `encoding/json`, `os`, `os/exec`, `strings`, `regexp`, `path/filepath`, `sort`, `time`, `bytes`)

---

### Task 1: Project Setup and Module Initialization

**Files:**
- Create: `go.mod`
- Create: `.gitignore`
- Test: Manual verification

**Step 1: Initialize Go module**

Run:
```bash
go mod init github.com/zuoc/nanocode-go
echo "go 1.25.2" >> go.mod
cat go.mod
```

Expected output:
```
module github.com/zuoc/nanocode-go

go 1.25.2
```

**Step 2: Create .gitignore**

Create `.gitignore`:
```
nanocode-go
*.exe
.env
.DS_Store
```

**Step 3: Verify Go version**

Run:
```bash
go version
```

Expected: `go version go1.25.2`

**Step 4: Commit**

```bash
git add go.mod .gitignore
git commit -m "chore: initialize Go module for nanocode-go"
```

---

### Task 2: Core Data Structures and Constants

**Files:**
- Create: `nanocode.go` (initial structure)
- Test: `go build nanocode.go` compiles

**Step 1: Write data structures**

Create `nanocode.go` with core types:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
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
	Role       string          `json:"role"`
	Content    string          `json:"content,omitempty"`
	ToolCalls  []ToolCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

// ToolCall represents a tool invocation from the assistant
type ToolCall struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Function ToolFunction    `json:"function"`
}

// ToolFunction contains the tool name and arguments
type ToolFunction struct {
	Name      string          `json:"name"`
	Arguments string          `json:"arguments"`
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

func main() {
	fmt.Println("nanocode-go initialized")
}
```

**Step 2: Verify compilation**

Run:
```bash
go build nanocode.go
./nanocode
```

Expected:
```
nanocode-go initialized
```

**Step 3: Commit**

```bash
git add nanocode.go
git commit -m "feat: add core data structures and constants"
```

---

### Task 3: Tool Registry and Schemas

**Files:**
- Modify: `nanocode.go` (add after var Tools declaration)
- Test: Build and verify no compilation errors

**Step 1: Define tool schemas**

Add after `var Tools = map[string]Tool{}`:

```go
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
```

**Step 2: Verify compilation**

Run:
```bash
go build nanocode.go
```

Expected: No errors

**Step 3: Commit**

```bash
git add nanocode.go
git commit -m "feat: add OpenRouter-compatible tool schemas"
```

---

### Task 4: Tool Handlers - read, write, edit

**Files:**
- Modify: `nanocode.go` (add before main())
- Test: Build verification

**Step 1: Implement read tool**

Add after getToolSchemas():

```go
// toolRead reads a file and returns content with line numbers
func toolRead(args map[string]interface{}) (string, bool) {
	path, ok := args["path"].(string)
	if !ok {
		return "Error: path must be a string", true
	}

	offset := 0
	if v, ok := args["offset"].(float64); ok {
		offset = int(v)
	}

	limit := 100
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("Error reading file: %v", err), true
	}

	lines := strings.Split(string(content), "\n")
	start := offset
	if start < 0 {
		start = 0
	}
	if start >= len(lines) {
		return "", false
	}

	end := start + limit
	if end > len(lines) {
		end = len(lines)
	}

	var result strings.Builder
	for i := start; i < end; i++ {
		result.WriteString(fmt.Sprintf("%d: %s\n", i+1, lines[i]))
	}
	return result.String(), false
}

// toolWrite writes content to a file
func toolWrite(args map[string]interface{}) (string, bool) {
	path, ok := args["path"].(string)
	if !ok {
		return "Error: path must be a string", true
	}

	content, ok := args["content"].(string)
	if !ok {
		return "Error: content must be a string", true
	}

	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		return fmt.Sprintf("Error writing file: %v", err), true
	}

	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), false
}

// toolEdit replaces a string in a file
func toolEdit(args map[string]interface{}) (string, bool) {
	path, ok := args["path"].(string)
	if !ok {
		return "Error: path must be a string", true
	}

	old, ok := args["old"].(string)
	if !ok {
		return "Error: old must be a string", true
	}

	new, ok := args["new"].(string)
	if !ok {
		return "Error: new must be a string", true
	}

	all := false
	if v, ok := args["all"].(bool); ok {
		all = v
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("Error reading file: %v", err), true
	}

	s := string(content)
	count := strings.Count(s, old)

	if count == 0 {
		return "Error: old string not found in file", true
	}

	if count > 1 && !all {
		return fmt.Sprintf("Error: found %d matches, use all=true to replace all occurrences", count), true
	}

	s = strings.ReplaceAll(s, old, new)
	err = os.WriteFile(path, []byte(s), 0644)
	if err != nil {
		return fmt.Sprintf("Error writing file: %v", err), true
	}

	return fmt.Sprintf("Successfully replaced %d occurrence(s)", count), false
}
```

**Step 2: Update Tools registry to include new handlers**

Replace `var Tools = map[string]Tool{}` with:

```go
// ToolRegistry maps tool names to Tool definitions
var Tools = map[string]Tool{
	"read": {
		Name:        "read",
		Description: "Read file contents with line numbers",
		Handler:     toolRead,
	},
	"write": {
		Name:        "write",
		Description: "Write content to a file",
		Handler:     toolWrite,
	},
	"edit": {
		Name:        "edit",
		Description: "Replace a string in a file",
		Handler:     toolEdit,
	},
}
```

**Step 3: Verify compilation**

Run:
```bash
go build nanocode.go
```

Expected: No errors

**Step 4: Commit**

```bash
git add nanocode.go
git commit -m "feat: implement read, write, edit tools"
```

---

### Task 5: Tool Handlers - glob, grep, bash

**Files:**
- Modify: `nanocode.go`
- Test: Build verification

**Step 1: Implement remaining tools**

Add after toolEdit:

```go
// toolGlob finds files matching a pattern, sorted by mod time
func toolGlob(args map[string]interface{}) (string, bool) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return "Error: pattern must be a string", true
	}

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Sprintf("Error: invalid pattern: %v", err), true
	}

	// Sort by modification time (newest first)
	sort.Slice(matches, func(i, j int) bool {
		fi, err1 := os.Stat(matches[i])
		fj, err2 := os.Stat(matches[j])
		if err1 != nil || err2 != nil {
			return err1 == nil // Files with errors go last
		}
		return fi.ModTime().After(fj.ModTime())
	})

	return strings.Join(matches, "\n"), false
}

// toolGrep searches files for regex pattern
func toolGrep(args map[string]interface{}) (string, bool) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return "Error: pattern must be a string", true
	}

	path, ok := args["path"].(string)
	if !ok {
		return "Error: path must be a string", true
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Sprintf("Error: invalid regex: %v", err), true
	}

	files, err := filepath.Glob(path)
	if err != nil {
		return fmt.Sprintf("Error: invalid path pattern: %v", err), true
	}

	var results []string
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil || info.IsDir() {
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			if re.MatchString(line) {
				results = append(results, fmt.Sprintf("%s:%d: %s", file, i+1, line))
			}
		}
	}

	return strings.Join(results, "\n"), false
}

// toolBash executes a shell command
func toolBash(args map[string]interface{}) (string, bool) {
	cmd, ok := args["cmd"].(string)
	if !ok {
		return "Error: cmd must be a string", true
	}

	out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
	output := string(out)
	if err != nil {
		return output + fmt.Sprintf("\nError: %v", err), true
	}
	return output, false
}
```

**Step 2: Update Tools registry**

Add to Tools map:

```go
"glob": {
	Name:        "glob",
	Description: "Find files matching a glob pattern",
	Handler:     toolGlob,
},
"grep": {
	Name:        "grep",
	Description: "Search files for regex pattern",
	Handler:     toolGrep,
},
"bash": {
	Name:        "bash",
	Description: "Execute a shell command",
	Handler:     toolBash,
},
```

**Step 3: Verify compilation**

Run:
```bash
go build nanocode.go
```

Expected: No errors

**Step 4: Commit**

```bash
git add nanocode.go
git commit -m "feat: implement glob, grep, bash tools"
```

---

### Task 6: OpenRouter API Client

**Files:**
- Modify: `nanocode.go` (add API client functions)
- Test: Manual test with valid API key

**Step 1: Implement API types**

Add after imports:

```go
// APIRequest represents the request body for OpenRouter
type APIRequest struct {
	Model       string                 `json:"model"`
	Messages    []Message              `json:"messages"`
	Tools       []map[string]interface{} `json:"tools,omitempty"`
	MaxTokens   int                    `json:"max_tokens"`
}

// APIResponse represents the response from OpenRouter
type APIResponse struct {
	ID      string   `json:"id"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Error   *APIError `json:"error,omitempty"`
}

// Choice represents a response choice
type Choice struct {
	Index        int             `json:"index"`
	Message      Message         `json:"message"`
	FinishReason string          `json:"finish_reason"`
}

// APIError represents an API error
type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}
```

**Step 2: Implement callOpenRouter function**

Add before main():

```go
// callOpenRouter sends a request to OpenRouter API
func callOpenRouter(messages []Message, tools []map[string]interface{}) (*APIResponse, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY environment variable not set")
	}

	model := os.Getenv("MODEL")
	if model == "" {
		model = "anthropic/claude-3.5-sonnet"
	}

	reqBody := APIRequest{
		Model:     model,
		Messages:  messages,
		Tools:     tools,
		MaxTokens: 4096,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://nanocode-go")
	req.Header.Set("X-Title", "nanocode-go")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", apiResp.Error.Message)
	}

	return &apiResp, nil
}
```

**Step 3: Verify compilation**

Run:
```bash
go build nanocode.go
```

Expected: No errors

**Step 4: Commit**

```bash
git add nanocode.go
git commit -m "feat: add OpenRouter API client"
```

---

### Task 7: Agentic Loop

**Files:**
- Modify: `nanocode.go` (rewrite main function)
- Test: Manual test with API key

**Step 1: Implement agentic loop**

Replace main() with:

```go
func main() {
	// Check for API key
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		fmt.Println(colorRed + "Error: OPENROUTER_API_KEY environment variable not set" + colorReset)
		fmt.Println("Get your key at: https://openrouter.ai/keys")
		os.Exit(1)
	}

	// Initialize conversation
	cwd, _ := os.Getwd()
	messages := []Message{
		{
			Role:    "system",
			Content: fmt.Sprintf("You are a concise coding assistant. Current working directory: %s", cwd),
		},
	}

	fmt.Println(colorGreen + "nanocode-go started. Type /q to quit, /c to clear conversation." + colorReset)
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	for {
		// Print prompt
		fmt.Print(colorYellow + "❯ " + colorReset)

		// Read user input
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			continue
		}
		input = strings.TrimSpace(input)

		// Handle special commands
		if input == "/q" || input == "exit" || input == "quit" {
			fmt.Println(colorGreen + "Goodbye!" + colorReset)
			break
		}
		if input == "/c" || input == "clear" {
			// Clear conversation (keep system message)
			messages = messages[:1]
			fmt.Println(colorGreen + "Conversation cleared." + colorReset)
			continue
		}
		if input == "" {
			continue
		}

		// Add user message
		messages = append(messages, Message{
			Role:    "user",
			Content: input,
		})

		// Agentic loop
		for {
			// Print separator
			fmt.Println(colorGreen + "────────────────────────────────────────" + colorReset)

			// Call API
			resp, err := callOpenRouter(messages, getToolSchemas())
			if err != nil {
				fmt.Printf(colorRed+"Error: %v"+colorReset+"\n", err)
				messages = messages[:len(messages)-1] // Remove last user message on error
				break
			}

			if len(resp.Choices) == 0 {
				fmt.Println(colorRed + "Error: empty response from API" + colorReset)
				break
			}

			assistantMsg := resp.Choices[0].Message

			// Add assistant message to history
			messages = append(messages, assistantMsg)

			// Print assistant text content
			if assistantMsg.Content != "" {
				fmt.Println(colorCyan + "⏺ " + assistantMsg.Content + colorReset)
			}

			// Check for tool calls
			if len(assistantMsg.ToolCalls) == 0 {
				// No tools requested, conversation turn complete
				break
			}

			// Execute tools
			var toolResults []Message
			for _, toolCall := range assistantMsg.ToolCalls {
				// Print tool call
				fmt.Printf("%s⏺ %s(%s)%s\n", colorGreen, toolCall.Function.Name, truncate(toolCall.Function.Arguments, 50), colorReset)

				// Parse arguments
				var args map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
					result := fmt.Sprintf("Error parsing arguments: %v", err)
					fmt.Printf("  ⎿  %s%s%s\n", colorRed, truncate(result, 100), colorReset)
					toolResults = append(toolResults, Message{
						Role:       "tool",
						ToolCallID: toolCall.ID,
						Content:    result,
					})
					continue
				}

				// Execute tool
				tool, exists := Tools[toolCall.Function.Name]
				if !exists {
					result := fmt.Sprintf("Error: unknown tool '%s'", toolCall.Function.Name)
					fmt.Printf("  ⎿  %s%s%s\n", colorRed, truncate(result, 100), colorReset)
					toolResults = append(toolResults, Message{
						Role:       "tool",
						ToolCallID: toolCall.ID,
						Content:    result,
					})
					continue
				}

				result, isError := tool.Handler(args)
				if isError {
					fmt.Printf("  ⎿  %s%s%s\n", colorRed, truncate(result, 200), colorReset)
				} else {
					fmt.Printf("  ⎿  %s\n", truncate(result, 200))
				}

				toolResults = append(toolResults, Message{
					Role:       "tool",
					ToolCallID: toolCall.ID,
					Content:    result,
				})
			}

			// Add tool results to messages and continue loop
			messages = append(messages, toolResults...)
		}
	}
}

// truncate shortens a string to maxLen characters
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
```

**Step 2: Add bufio import**

Add to imports:
```go
"bufio"
```

**Step 3: Verify compilation**

Run:
```bash
go build nanocode.go
```

Expected: No errors

**Step 4: Commit**

```bash
git add nanocode.go
git commit -m "feat: implement agentic loop with tool execution"
```

---

### Task 8: Testing and Polish

**Files:**
- Create: `test_file.txt` (temporary test file)
- Modify: Manual testing
- Test: All tools work correctly

**Step 1: Manual tool test**

Create test scenario:

```bash
# Create a test file
echo "Hello World
Line 2
Line 3" > test_file.txt

# Build
go build nanocode.go

# Test with API (requires OPENROUTER_API_KEY)
export OPENROUTER_API_KEY="your-key"
./nanocode
```

Try these commands in the REPL:
- `read test_file.txt` - Should show file with line numbers
- `glob *.go` - Should show nanocode.go
- `grep "func.*main" *.go` - Should find main function
- `bash echo "test"` - Should output "test"

**Step 2: Create README**

Create `README.md`:

```markdown
# nanocode-go

Minimal Claude Code alternative in Go. Single file, zero dependencies, ~300 lines.

## Features

- Full agentic loop with tool use
- Tools: `read`, `write`, `edit`, `glob`, `grep`, `bash`
- Conversation history
- Colored terminal output
- OpenRouter API support

## Installation

```bash
go build nanocode.go
```

## Usage

```bash
export OPENROUTER_API_KEY="your-key"
./nanocode
```

### Commands

- `/c` or `clear` - Clear conversation history
- `/q` or `exit` or `quit` - Quit

## Tools

| Tool | Description |
|------|-------------|
| `read` | Read file with line numbers |
| `write` | Write content to file |
| `edit` | Replace string in file |
| `glob` | Find files by pattern |
| `grep` | Search files with regex |
| `bash` | Execute shell command |

## License

MIT
```

**Step 3: Clean up test file**

```bash
rm test_file.txt
```

**Step 4: Final commit**

```bash
git add README.md
git commit -m "docs: add README with usage instructions"
```

**Step 5: Verify final build**

```bash
go build nanocode.go
ls -lh nanocode-go
wc -l nanocode.go
```

Expected: Binary ~5-10MB, source ~300 lines

---

## Post-Implementation Checklist

After completing all tasks:

- [ ] All 6 tools work correctly
- [ ] Agentic loop completes properly
- [ ] Colors display correctly in terminal
- [ ] API error handling works
- [ ] Special commands (/c, /q) work
- [ ] README is accurate
- [ ] File is under 350 lines
- [ ] No external dependencies

**Performance Considerations:**
- API timeout is 120 seconds (adequate for most requests)
- File reads are limited to prevent memory issues
- Tool results are truncated for display but full results sent to API

**Known Limitations:**
- Single-threaded (Go routines not needed for this scale)
- No persistent conversation storage
- No streaming responses (OpenRouter supports it but adds complexity)

---

## Testing Commands Reference

```bash
# Build
go build nanocode.go

# Run with API key
export OPENROUTER_API_KEY="sk-or-v1-..."
./nanocode

# Test each tool:
❯ read go.mod
❯ glob *.go
❯ grep "func" *.go
❯ bash ls -la
❯ write test.txt "Hello"
❯ edit test.txt "Hello" "World"
```
