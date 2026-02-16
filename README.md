# nanocode-go

Minimal Claude Code alternative in Go. Single file, zero dependencies, ~1280 lines.

A faithful Go port of [nanocode](https://github.com/1rgs/nanocode) with full feature parity.

## Features

- Full agentic loop with tool use
- 8 tools: `read`, `write`, `edit`, `glob`, `grep`, `bash`, `web_fetch`, `web_search`
- Conversation history (limited to 50 messages)
- Colored terminal output with markdown rendering (**bold**)
- OpenRouter API support with configurable model
- Real-time bash output streaming with 30s timeout
- Recursive glob/grep patterns (`**/*.go`)
- Dynamic UI (separator width, startup banner)

## Installation

```bash
go build nanocode.go
```

Or build with custom output name:
```bash
go build -o nanocode-go nanocode.go
```

## Usage

```bash
export OPENROUTER_API_KEY="your-key"
./nanocode
```

Optional: Set a specific model (default: anthropic/claude-3.5-sonnet)
```bash
export MODEL="openai/gpt-4o"
export OPENROUTER_API_KEY="your-key"
./nanocode
```

### Commands

- `/c` - Clear conversation history
- `/q` - Quit

## Tools

| Tool | Description |
|------|-------------|
| `read` | Read file with line numbers (default: entire file) |
| `write` | Write content to file |
| `edit` | Replace string in file (unique match required) |
| `glob` | Find files by pattern, supports recursive `**/*.go` |
| `grep` | Search files with regex (max 50 results) |
| `bash` | Execute shell command with 30s timeout, streaming output |
| `web_fetch` | Fetch content from URL with safety checks |
| `web_search` | Search the web using DuckDuckGo |

### Tool Examples

```bash
# Read entire file
❯ read go.mod

# Read specific lines
❯ read nanocode.go offset=100 limit=50

# Find Go files recursively
❯ glob **/*.go

# Search in specific directory
❯ glob **/*.go path=src/

# Grep with regex (max 50 results)
❯ grep "func.*main" **/*.go

# Bash with real-time output
❯ bash go test ./...

# Fetch web content
❯ web_fetch https://example.com

# Search the web
❯ web_search "golang best practices"
```

## Example Session

```
  Model: anthropic/claude-3.5-sonnet
  API: OpenRouter

nanocode-go started.

❯ what files are here?
────────────────────────────────────────
⏺ Glob(**/*.go)
  ⎿  nanocode.go

⏺ There's **one Go file**: nanocode.go
```

## Differences from Original

This Go version maintains feature parity with the original Python nanocode:

- ✅ All 8 tools implemented
- ✅ Recursive glob/grep with `**` patterns
- ✅ Real-time bash output streaming
- ✅ 30 second bash timeout
- ✅ Grep results limited to 50
- ✅ Markdown **bold** rendering
- ✅ Dynamic terminal width separator (max 80 chars)
- ✅ Startup model/API display
- ✅ HTTP status code checking
- ✅ Conversation length limiting

## License

MIT
