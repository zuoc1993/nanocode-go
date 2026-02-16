# AGENTS.md

## Project Overview

**nanocode-go** - Minimal Claude Code alternative written in Go. Single file (~931 lines), zero external dependencies, feature-parity with original Python nanocode.

**Key Features:**
- Agentic coding loop with 6 tools: read, write, edit, glob, grep, bash
- OpenRouter API support with configurable models
- Recursive file patterns (`**/*.go`)
- Real-time bash output streaming with 30s timeout
- Markdown bold rendering in terminal
- Dynamic UI (separator width, model display)

**Tech Stack:**
- Go 1.25.2
- Standard library only (no external deps)
- OpenRouter API for LLM access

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

**Test Coverage:** 43 test cases covering all 6 tools and helper functions.

## Project Structure

```
.
├── nanocode.go          # Main implementation (~931 lines)
├── nanocode_test.go     # Unit tests (43 test cases)
├── go.mod               # Go module definition
├── README.md            # User documentation
└── docs/plans/          # Implementation plans
```

## Code Guidelines

### Adding a New Tool

1. **Define tool in `Tools` map** (around line 60):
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
    // Extract arguments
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
2. API call with tool schemas
3. Assistant response (text + tool_calls)
4. Execute tools, collect results
5. Send tool_results back to API
6. Repeat until no more tool_calls

**Message Structure:**
- `role`: "system", "user", "assistant", "tool"
- `content`: text content
- `tool_calls`: array of requested tool calls
- `tool_call_id`: for tool result association

**Tool Execution Flow:**
1. Parse `tool_calls` from assistant response
2. Lookup tool in `Tools` map by name
3. Parse JSON arguments
4. Execute handler function
5. Collect (result, isError)
6. Format output with colors
7. Add to messages as tool result
