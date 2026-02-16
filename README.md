# nanocode-go

Minimal Claude Code alternative in Go. Single file, zero dependencies, ~860 lines.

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

## Example

```
nanocode-go started. Type /q to quit, /c to clear conversation.

❯ what files are here?
────────────────────────────────────────
⏺ Glob(*.go)
  ⎿  nanocode.go

⏺ There's one Go file: nanocode.go
```

## License

MIT
