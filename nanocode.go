package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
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
	"web_fetch": {
		Name:        "web_fetch",
		Description: "Fetch content from a URL (HTTP GET)",
		Handler:     toolWebFetch,
	},
	"web_search": {
		Name:        "web_search",
		Description: "Search the web using DuckDuckGo and return results",
		Handler:     toolWebSearch,
	},
}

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

	// Default limit is entire file (from offset to end)
	end := len(lines)
	if v, ok := args["limit"].(float64); ok && v > 0 {
		limit := int(v)
		end = start + limit
		if end > len(lines) {
			end = len(lines)
		}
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

	newStr, ok := args["new"].(string)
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

	s = strings.ReplaceAll(s, old, newStr)
	err = os.WriteFile(path, []byte(s), 0644)
	if err != nil {
		return fmt.Sprintf("Error writing file: %v", err), true
	}

	return fmt.Sprintf("Successfully replaced %d occurrence(s)", count), false
}

// toolGlob finds files matching a pattern, sorted by mod time
// Supports recursive patterns like "**/*.go" by walking directories
func toolGlob(args map[string]interface{}) (string, bool) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return "Error: pattern must be a string", true
	}

	// Get path prefix (like Python version: path + "/" + pat)
	path := "."
	if v, ok := args["path"].(string); ok && v != "" {
		path = v
	}

	// Concatenate path and pattern, avoiding double slashes
	fullPattern := filepath.Join(path, pattern)

	var matches []string

	// Check if pattern contains ** (recursive glob)
	if strings.Contains(fullPattern, "**") {
		// Split into base directory and pattern
		parts := strings.SplitN(fullPattern, "**", 2)
		baseDir := parts[0]
		if baseDir == "" {
			baseDir = "."
		}
		// Pattern after ** (e.g., "/*.go" becomes "*.go")
		suffixPattern := ""
		if len(parts) > 1 {
			suffixPattern = strings.TrimPrefix(parts[1], "/")
		}

		// Walk directory recursively
		err := filepath.Walk(baseDir, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip files we can't access
			}
			if info.IsDir() {
				return nil // Skip directories
			}

			// Check if file matches suffix pattern
			if suffixPattern != "" {
				// Get relative path from baseDir
				relPath, _ := filepath.Rel(baseDir, filePath)
				// Match against the suffix pattern
				// For recursive matching, we need to match the filename part
				// e.g., "**/*.go" should match "subdir/file.go"
				matched := false
				if strings.Contains(suffixPattern, "/") || strings.Contains(suffixPattern, string(filepath.Separator)) {
					// Pattern has directory components, match full relative path
					matched, _ = filepath.Match(suffixPattern, relPath)
				} else {
					// Pattern is just filename (e.g., "*.go"), match any file with that suffix
					matched, _ = filepath.Match(suffixPattern, filepath.Base(relPath))
				}
				if matched {
					matches = append(matches, filePath)
				}
			} else {
				matches = append(matches, filePath)
			}
			return nil
		})
		if err != nil {
			return fmt.Sprintf("Error walking directory: %v", err), true
		}
	} else {
		// Standard glob (non-recursive)
		var err error
		matches, err = filepath.Glob(fullPattern)
		if err != nil {
			return fmt.Sprintf("Error: invalid pattern: %v", err), true
		}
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
// Supports recursive search and file patterns like "**/*.go"
func toolGrep(args map[string]interface{}) (string, bool) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return "Error: pattern must be a string", true
	}

	path := "."
	if v, ok := args["path"].(string); ok && v != "" {
		path = v
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Sprintf("Error: invalid regex: %v", err), true
	}

	var files []string

	// Check if path contains ** (recursive glob)
	if strings.Contains(path, "**") {
		// Split into base directory and pattern
		parts := strings.SplitN(path, "**", 2)
		baseDir := parts[0]
		if baseDir == "" {
			baseDir = "."
		}
		// Pattern after ** (e.g., "/*.go" becomes "*.go")
		suffixPattern := ""
		if len(parts) > 1 {
			suffixPattern = strings.TrimPrefix(parts[1], "/")
		}

		// Walk directory recursively
		err := filepath.Walk(baseDir, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip files we can't access
			}
			if info.IsDir() {
				return nil // Skip directories
			}

			// Check if file matches suffix pattern
			if suffixPattern != "" {
				// Get relative path from baseDir
				relPath, _ := filepath.Rel(baseDir, filePath)
				// Match against the suffix pattern
				// For recursive matching, we need to match the filename part
				// e.g., "**/*.go" should match "subdir/file.go"
				matched := false
				if strings.Contains(suffixPattern, "/") || strings.Contains(suffixPattern, string(filepath.Separator)) {
					// Pattern has directory components, match full relative path
					matched, _ = filepath.Match(suffixPattern, relPath)
				} else {
					// Pattern is just filename (e.g., "*.go"), match any file with that suffix
					matched, _ = filepath.Match(suffixPattern, filepath.Base(relPath))
				}
				if matched {
					files = append(files, filePath)
				}
			} else {
				files = append(files, filePath)
			}
			return nil
		})
		if err != nil {
			return fmt.Sprintf("Error walking directory: %v", err), true
		}
	} else {
		// Standard glob (non-recursive)
		var err error
		files, err = filepath.Glob(path)
		if err != nil {
			return fmt.Sprintf("Error: invalid path pattern: %v", err), true
		}
	}

	var results []string
	const maxResults = 50 // Limit results like Python version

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
				if len(results) >= maxResults {
					return strings.Join(results, "\n"), false
				}
			}
		}
	}

	return strings.Join(results, "\n"), false
}

// toolWebFetch fetches content from a URL using HTTP GET
func toolWebFetch(args map[string]interface{}) (string, bool) {
	urlStr, ok := args["url"].(string)
	if !ok {
		return "Error: url must be a string", true
	}

	// Validate URL format and scheme
	u, err := url.Parse(urlStr)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "Error: invalid URL format (must be http or https)", true
	}

	// Block access to localhost and private networks for security
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" || strings.HasPrefix(host, "192.168.") ||
		strings.HasPrefix(host, "10.") || strings.HasPrefix(host, "172.") {
		return "Error: access to localhost or private networks is not allowed", true
	}

	// Default max length is 50000 characters
	maxLength := 50000
	if v, ok := args["max_length"].(float64); ok && v > 0 {
		maxLength = int(v)
		// Hard upper limit to prevent abuse
		if maxLength > 100000 {
			maxLength = 100000
		}
	}

	// Create request with timeout and redirect limit
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return fmt.Sprintf("Error creating request: %v", err), true
	}

	// Set User-Agent to avoid being blocked by some sites
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; nanocode-go/1.0)")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("Error fetching URL: %v", err), true
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("HTTP Error %d", resp.StatusCode), true
	}

	// Use LimitReader to avoid reading huge responses into memory
	limitedReader := io.LimitReader(resp.Body, int64(maxLength)+1)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return fmt.Sprintf("Error reading response: %v", err), true
	}

	content := string(body)

	// Truncate if content exceeds max length
	if len(content) > maxLength {
		content = content[:maxLength] + fmt.Sprintf("\n\n[Content truncated. Total length: %d+ characters]", maxLength)
	}

	return content, false
}

// SearchResult represents a single web search result
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

// Pre-compiled regex patterns for web search parsing
var (
	// titleRegex matches DuckDuckGo result links
	titleRegex = regexp.MustCompile(`<a[^>]*class="result__a"[^>]*href="([^"]*)"[^>]*>([^<]*)</a>`)
	// snippetRegex matches DuckDuckGo result snippets
	snippetRegex = regexp.MustCompile(`<a[^>]*class="result__snippet"[^>]*href="[^"]*"[^>]*>([^<]*)</a>`)
	// altRegex for alternative result format
	altRegex = regexp.MustCompile(`<result[^>]*url="([^"]*)"[^>]*>([^<]*)</result>`)
	// htmlTagRegex for cleaning HTML tags
	htmlTagRegex = regexp.MustCompile(`<[^>]*>`)
	// whitespaceRegex for normalizing whitespace
	whitespaceRegex = regexp.MustCompile(`\s+`)
)

// isSafeURL checks if a URL is safe (not localhost or private network)
func isSafeURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	// Require scheme and host
	if u.Scheme == "" || u.Host == "" {
		return false
	}

	host := strings.ToLower(u.Hostname())
	// Block localhost and private networks
	if host == "localhost" || host == "127.0.0.1" ||
		strings.HasPrefix(host, "192.168.") ||
		strings.HasPrefix(host, "10.") ||
		strings.HasPrefix(host, "172.") {
		return false
	}
	return true
}

// cleanHTML removes HTML tags and decodes common entities
func cleanHTML(s string) string {
	// Remove HTML tags
	s = htmlTagRegex.ReplaceAllString(s, "")

	// Decode common HTML entities
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")

	// Clean up whitespace
	s = whitespaceRegex.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)

	return s
}

// toolWebSearch searches the web using DuckDuckGo
func toolWebSearch(args map[string]interface{}) (string, bool) {
	query, ok := args["query"].(string)
	if !ok || query == "" {
		return "Error: query must be a non-empty string", true
	}

	// Default max results is 10, maximum is 20
	maxResults := 10
	if v, ok := args["max_results"].(float64); ok && v > 0 {
		maxResults = int(v)
		if maxResults > 20 {
			maxResults = 20
		}
	}

	// Build DuckDuckGo HTML search URL
	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return fmt.Sprintf("Error creating request: %v", err), true
	}

	// Set User-Agent to avoid being blocked
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("Error performing search: %v", err), true
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("HTTP Error %d", resp.StatusCode), true
	}

	// Read response body with limit
	limitedReader := io.LimitReader(resp.Body, 1024*1024) // 1MB limit
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return fmt.Sprintf("Error reading response: %v", err), true
	}

	htmlContent := string(body)

	// Parse results using pre-compiled regex
	var results []SearchResult
	seenURLs := make(map[string]bool) // For deduplication

	titleMatches := titleRegex.FindAllStringSubmatch(htmlContent, -1)
	snippetMatches := snippetRegex.FindAllStringSubmatch(htmlContent, -1)

	// Build results from matches
	for i := 0; i < len(titleMatches) && len(results) < maxResults; i++ {
		if len(titleMatches[i]) >= 3 {
			resultURL := titleMatches[i][1]

			// Skip unsafe URLs (localhost, private networks)
			if !isSafeURL(resultURL) {
				continue
			}

			// Skip duplicate URLs
			if seenURLs[resultURL] {
				continue
			}
			seenURLs[resultURL] = true

			result := SearchResult{
				URL:   resultURL,
				Title: cleanHTML(titleMatches[i][2]),
			}
			// Add snippet if available
			if i < len(snippetMatches) && len(snippetMatches[i]) >= 2 {
				result.Snippet = cleanHTML(snippetMatches[i][1])
			}
			results = append(results, result)
		}
	}

	// If no results found via regex, try alternative parsing
	if len(results) == 0 {
		altMatches := altRegex.FindAllStringSubmatch(htmlContent, -1)
		for i := 0; i < len(altMatches) && len(results) < maxResults; i++ {
			if len(altMatches[i]) >= 3 {
				resultURL := altMatches[i][1]

				// Skip unsafe URLs and duplicates
				if !isSafeURL(resultURL) || seenURLs[resultURL] {
					continue
				}
				seenURLs[resultURL] = true

				results = append(results, SearchResult{
					URL:   resultURL,
					Title: cleanHTML(altMatches[i][2]),
				})
			}
		}
	}

	if len(results) == 0 {
		return "No search results found", false
	}

	// Format results as JSON
	jsonResults, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error formatting results: %v", err), true
	}

	return string(jsonResults), false
}

// toolBash executes a shell command with 30 second timeout
// Streams output in real-time for better UX
func toolBash(args map[string]interface{}) (string, bool) {
	cmd, ok := args["cmd"].(string)
	if !ok {
		return "Error: cmd must be a string", true
	}

	// Create context with 30 second timeout (matching Python version)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create command with context
	command := exec.CommandContext(ctx, "sh", "-c", cmd)

	// Get stdout and stderr pipes for streaming
	stdout, err := command.StdoutPipe()
	if err != nil {
		return fmt.Sprintf("Error creating stdout pipe: %v", err), true
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return fmt.Sprintf("Error creating stderr pipe: %v", err), true
	}

	// Start the command
	if err := command.Start(); err != nil {
		return fmt.Sprintf("Error starting command: %v", err), true
	}

	// Read output in real-time
	var outputLines []string
	var mu sync.Mutex

	// Function to read from a pipe
	readPipe := func(pipe io.Reader, prefix string) {
		scanner := bufio.NewScanner(pipe)
		for scanner.Scan() {
			line := scanner.Text()
			mu.Lock()
			outputLines = append(outputLines, line)
			mu.Unlock()
			// Print in real-time like Python version
			fmt.Printf("  %s %s\n", prefix, line)
		}
	}

	// Read stdout and stderr concurrently
	go readPipe(stdout, "│")
	go readPipe(stderr, "│")

	// Wait for command to complete
	err = command.Wait()

	// Check for timeout
	if ctx.Err() == context.DeadlineExceeded {
		return "Error: command timed out after 30 seconds", true
	}

	// Collect all output
	mu.Lock()
	output := strings.Join(outputLines, "\n")
	mu.Unlock()

	if err != nil {
		return output + fmt.Sprintf("\nError: %v", err), true
	}
	return output, false
}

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
							"description": "Maximum number of lines to read (default: entire file)",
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
				"description": "Find files matching a glob pattern. Results sorted by modification time (newest first). Supports recursive patterns like '**/*.go'.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"pattern": map[string]string{
							"type":        "string",
							"description": "Glob pattern like '**/*.go' or 'src/*.txt'",
						},
						"path": map[string]interface{}{
							"type":        "string",
							"description": "Base path to search in (default: current directory)",
							"default":     ".",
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
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "web_fetch",
				"description": "Fetch content from a URL (HTTP GET). Returns the response body.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"url": map[string]string{
							"type":        "string",
							"description": "URL to fetch",
						},
						"max_length": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum characters to return (default: 50000)",
							"default":     50000,
						},
					},
					"required": []string{"url"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "web_search",
				"description": "Search the web using DuckDuckGo and return results. Returns JSON array with title, url, and snippet fields.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]string{
							"type":        "string",
							"description": "Search query string",
						},
						"max_results": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of results to return (default: 10, max: 20)",
							"default":     10,
						},
					},
					"required": []string{"query"},
				},
			},
		},
	}
}

// APIRequest represents the request body for OpenRouter
type APIRequest struct {
	Model     string                   `json:"model"`
	Messages  []Message                `json:"messages"`
	Tools     []map[string]interface{} `json:"tools,omitempty"`
	MaxTokens int                      `json:"max_tokens"`
}

// APIResponse represents the response from OpenRouter
type APIResponse struct {
	ID      string    `json:"id"`
	Model   string    `json:"model"`
	Choices []Choice  `json:"choices"`
	Error   *APIError `json:"error,omitempty"`
}

// Choice represents a response choice
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// APIError represents an API error
type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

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
		MaxTokens: 8192,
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

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", apiResp.Error.Message)
	}

	return &apiResp, nil
}

// truncate shortens a string to maxLen characters
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// getTerminalWidth returns the terminal width, capped at 80
func getTerminalWidth() int {
	// Try to get terminal width using stty
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 40 // fallback
	}

	var rows, cols int
	fmt.Sscanf(string(out), "%d %d", &rows, &cols)
	if cols > 80 {
		return 80
	}
	if cols < 20 {
		return 40 // minimum reasonable width
	}
	return cols
}

// getSeparator returns a separator line of appropriate width
func getSeparator() string {
	width := getTerminalWidth()
	return strings.Repeat("─", width)
}

// renderMarkdown converts basic markdown to terminal formatting
// Supports: **bold** → bold text
func renderMarkdown(s string) string {
	// Replace **text** with bold ANSI codes
	// Use a simple regex-like approach
	var result strings.Builder
	i := 0
	for i < len(s) {
		if i+1 < len(s) && s[i] == '*' && s[i+1] == '*' {
			// Found **, look for closing **
			end := i + 2
			for end+1 < len(s) {
				if s[end] == '*' && s[end+1] == '*' {
					// Found closing **
					content := s[i+2 : end]
					result.WriteString("\033[1m") // Bold on
					result.WriteString(content)
					result.WriteString("\033[0m") // Reset
					i = end + 2
					break
				}
				end++
			}
			if end+1 >= len(s) {
				// No closing ** found, treat as literal
				result.WriteByte(s[i])
				i++
			}
		} else {
			result.WriteByte(s[i])
			i++
		}
	}
	return result.String()
}

func main() {
	// Check for API key
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		fmt.Println(colorRed + "Error: OPENROUTER_API_KEY environment variable not set" + colorReset)
		fmt.Println("Get your key at: https://openrouter.ai/keys")
		os.Exit(1)
	}

	// Initialize conversation
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "unknown"
	}

	// Get current time for system prompt
	currentTime := time.Now().Format("2006-01-02 15:04:05 MST")

	// Build system prompt with base guidelines
	systemPrompt := fmt.Sprintf(`You are an expert coding assistant powered by nanocode-go.

## Context
- Current time: %s
- Working directory: %s

## Guidelines
1. Think before acting - understand the task and codebase first
2. Plan before implementing - break complex tasks into steps
3. Write production-quality code with proper error handling
4. Test your changes and verify they work
5. Be concise but thorough in your explanations
6. Never commit secrets or sensitive data

## Response Format
1. Brief analysis
2. Explanation of approach
3. Tool executions
4. Summary of changes`, currentTime, cwd)

	// Try to load AGENTS.md and append to system prompt if exists
	agentsPath := filepath.Join(cwd, "AGENTS.md")
	if content, err := os.ReadFile(agentsPath); err == nil {
		systemPrompt += "\n\n## Project Guidelines (from AGENTS.md)\n" + string(content)
	}

	messages := []Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
	}

	const maxMessages = 50 // Limit conversation to prevent OOM and token limits

	// Get model and provider info for display
	model := os.Getenv("MODEL")
	if model == "" {
		model = "anthropic/claude-3.5-sonnet"
	}
	provider := "OpenRouter"

	// Display startup banner
	fmt.Println()
	fmt.Printf("  %s %s%s%s\n", colorGreen+"Model:"+colorReset, colorCyan, model, colorReset)
	fmt.Printf("  %s %s%s%s\n", colorGreen+"API:"+colorReset, colorCyan, provider, colorReset)
	fmt.Println()
	fmt.Println(colorGreen + "nanocode-go started." + colorReset)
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
		if input == "/q" || input == "quit" {
			fmt.Println(colorGreen + "Goodbye!" + colorReset)
			break
		}
		if input == "/c" {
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

		// Truncate conversation if too long (keep system message + last N messages)
		if len(messages) > maxMessages {
			messages = append(messages[:1], messages[len(messages)-maxMessages+1:]...)
		}

		// Agentic loop
		for {
			// Print separator with dynamic width
			fmt.Println(colorGreen + getSeparator() + colorReset)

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

			// Print assistant text content with markdown rendering
			if assistantMsg.Content != "" {
				fmt.Println(colorCyan + "⏺ " + renderMarkdown(assistantMsg.Content) + colorReset)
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
