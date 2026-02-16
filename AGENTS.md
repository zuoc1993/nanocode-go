# AGENTS.md

## Project Overview

**nanocode-go** - Professional coding agent in Go. Single file (~1280 lines), zero external dependencies, feature-parity with Claude Code.

**Key Features:**
- Agentic coding loop with 8 tools: read, write, edit, glob, grep, bash, web_fetch, web_search
- Professional system prompt with best practices
- OpenRouter API support with configurable models
- Recursive file patterns (`**/*.go`)
- Real-time bash output streaming with 30s timeout
- Markdown bold rendering in terminal
- Dynamic UI (separator width, model display)
- AGENTS.md auto-discovery on startup

**Tech Stack:**
- Go 1.25.2
- Standard library only (no external deps)
- OpenRouter API for LLM access

## Development Workflow

When working on this project, follow this workflow:

### 1. ANALYZE
Before writing code, understand the codebase:
```bash
# Use glob to find relevant files
glob **/*.go

# Use grep to search for patterns
grep "func.*tool" *.go

# Read existing code to understand patterns
read nanocode.go
```

### 2. PLAN
Create an implementation plan before coding:
- Break complex tasks into smaller steps
- Consider edge cases and error handling
- Plan your tests before implementation

### 3. IMPLEMENT
Write production-quality code:
- Follow existing code style
- Add error handling
- Keep functions focused and small
- Use meaningful variable names

### 4. TEST
Always write and run tests:
```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestToolNew

# Check coverage
go test -cover
```

### 5. VERIFY
Before considering done:
- Ensure all tests pass
- Verify code compiles: `go build nanocode.go`
- Check no new external dependencies introduced

## Quick Start

```bash
# Build
go build nanocode.go

# Or with custom binary name
go build -o nanocode-go nanocode.go

# Run (requires OPENROUTER_API_KEY)
export OPENROUTER_API_KEY="sk-or-v1-..."
./nanocode-go
```

## Testing

```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestToolRead

# Run with coverage
go test -cover
```

**Test Coverage:** 55 test cases covering all 8 tools and helper functions.

## Project Structure

```
.
├── nanocode.go          # Main implementation (~1280 lines)
├── nanocode_test.go     # Unit tests (55 test cases)
├── go.mod               # Go module definition
├── README.md            # User documentation
├── AGENTS.md            # This file - agent guidelines
└── docs/plans/          # Implementation plans
```

## Code Guidelines

### Adding a New Tool

1. **Define tool in `Tools` map** (around line 90):
```go
"newtool": {
    Name:        "newtool",
    Description: "Description of what it does",
    Handler:     toolNewtool,
},
```

2. **Implement handler function**:
```go
func toolNewtool(args map[string]interface{}) (string, bool) {
    // Extract arguments with type checking
    param, ok := args["param"].(string)
    if !ok {
        return "Error: param must be a string", true
    }
    
    // Do work
    result := doSomething(param)
    
    // Return (result, isError)
    return result, false
}
```

3. **Add schema in `getToolSchemas()`**:
```go
{
    "type": "function",
    "function": map[string]interface{}{
        "name":        "newtool",
        "description": "Description...",
        "parameters": map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "param": map[string]string{
                    "type":        "string",
                    "description": "Parameter description",
                },
            },
            "required": []string{"param"},
        },
    },
},
```

4. **Add unit tests** in `nanocode_test.go`:
```go
func TestToolNewtool(t *testing.T) {
    tests := []struct {
        name    string
        args    map[string]interface{}
        want    string
        wantErr bool
    }{
        // Test cases...
    }
    // Run tests...
}
```

### Code Style

- **No external dependencies** - only use Go standard library
- **Function signature**: `func(args map[string]interface{}) (string, bool)`
  - Returns: `(result, isError)`
- **Error messages**: Start with "Error: " and be descriptive
- **Line count**: Keep single-file architecture (~900-1000 lines acceptable)
- **Tests**: Table-driven tests with `t.TempDir()` for file operations
- **Comments**: Add comments for complex logic and public functions

### Key Constants

- `maxMessages = 50` - Conversation history limit
- `maxResults = 50` - Grep result limit
- `30 * time.Second` - Bash command timeout
- `8192` - API max_tokens

## Common Tasks

### Update max_tokens

Edit line in `callOpenRouter()`:
```go
MaxTokens: 8192,  // Change this value
```

### Change default model

Edit in `callOpenRouter()`:
```go
model := os.Getenv("MODEL")
if model == "" {
    model = "anthropic/claude-3.5-sonnet"  // Change default here
}
```

### Add new command alias

Edit in `main()` around the special commands section:
```go
if input == "/q" || input == "quit" {  // Add alias here
    fmt.Println(colorGreen + "Goodbye!" + colorReset)
    break
}
```

## Tool Reference

### read
Read file contents with line numbers.
- `path`: file path (required)
- `offset`: line number to start from (default: 0)
- `limit`: max lines to read (default: entire file)

### write
Write content to a file.
- `path`: file path (required)
- `content`: content to write (required)

### edit
Replace string in a file.
- `path`: file path (required)
- `old`: string to replace (required)
- `new`: replacement string (required)
- `all`: replace all occurrences (default: false)

### glob
Find files matching a pattern.
- `pattern`: glob pattern like "**/*.go" (required)
- `path`: base directory (default: current directory)

### grep
Search files for regex pattern.
- `pattern`: regex pattern (required)
- `path`: file path or glob pattern (default: ".")
- Max 50 results returned

### bash
Execute shell command with 30s timeout.
- `cmd`: command to execute (required)
- Real-time streaming output

### web_fetch
Fetch content from URL (HTTP GET).
- `url`: URL to fetch (required)
- `max_length`: max characters (default: 50000, max: 100000)
- Security: blocks localhost and private networks

### web_search
Search the web using DuckDuckGo.
- `query`: search query string (required)
- `max_results`: max results to return (default: 10, max: 20)
- Returns: JSON array with title, url, and snippet fields
- Security: filters out localhost and private network URLs

## API Integration

The project uses OpenRouter API with the following headers:
- `Authorization: Bearer <OPENROUTER_API_KEY>`
- `HTTP-Referer: https://nanocode-go`
- `X-Title: nanocode-go`

API endpoint: `https://openrouter.ai/api/v1/chat/completions`

## Troubleshooting

**Build errors:**
- Ensure Go 1.25.2+ installed: `go version`
- Check no external imports added accidentally

**Test failures:**
- Tests use `t.TempDir()` which auto-cleans
- Some tests run shell commands (bash tool)
- Separator test may fail in non-terminal environments (CI)

**Runtime errors:**
- Verify `OPENROUTER_API_KEY` is set
- Check API key has credits at openrouter.ai
- Ensure model name is correct if using custom MODEL env var

## Architecture Notes

**Agentic Loop:**
1. User input → messages slice
2. System prompt + AGENTS.md (if exists) loaded
3. API call with tool schemas
4. Assistant response (text + tool_calls)
5. Execute tools, collect results
6. Send tool_results back to API
7. Repeat until no more tool_calls

**Message Structure:**
- `role`: "system", "user", "assistant", "tool"
- `content`: text content
- `tool_calls`: array of requested tool calls
- `tool_call_id`: for tool result association

**System Prompt Features:**
- Professional coding assistant persona
- 7 core principles (think, plan, implement, test, tools, concise, safety)
- Context: time, directory, available tools
- Structured response format

**Tool Execution Flow:**
1. Parse `tool_calls` from assistant response
2. Lookup tool in `Tools` map by name
3. Parse JSON arguments
4. Execute handler function
5. Collect (result, isError)
6. Format output with colors
7. Add to messages as tool result
