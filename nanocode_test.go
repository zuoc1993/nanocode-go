package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Test toolRead
func TestToolRead(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]interface{}
		want    string
		wantErr bool
		setup   func(t *testing.T) string
	}{
		{
			name: "read entire file",
			args: map[string]interface{}{"path": "test.txt"},
			want: "1: line1\n2: line2\n3: line3\n",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				path := filepath.Join(dir, "test.txt")
				os.WriteFile(path, []byte("line1\nline2\nline3"), 0644)
				return path
			},
		},
		{
			name: "read with offset and limit",
			args: map[string]interface{}{"path": "test.txt", "offset": 1.0, "limit": 1.0},
			want: "2: line2\n",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				path := filepath.Join(dir, "test.txt")
				os.WriteFile(path, []byte("line1\nline2\nline3"), 0644)
				return path
			},
		},
		{
			name:    "file not found",
			args:    map[string]interface{}{"path": "/nonexistent/file.txt"},
			wantErr: true,
			setup:   func(t *testing.T) string { return "/nonexistent/file.txt" },
		},
		{
			name:    "invalid path type",
			args:    map[string]interface{}{"path": 123},
			wantErr: true,
			setup:   func(t *testing.T) string { return "" },
		},
		{
			name: "offset beyond file",
			args: map[string]interface{}{"path": "test.txt", "offset": 100.0},
			want: "",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				path := filepath.Join(dir, "test.txt")
				os.WriteFile(path, []byte("line1\nline2"), 0644)
				return path
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t)
			if path != "" {
				tt.args["path"] = path
			}
			got, isErr := toolRead(tt.args)
			if isErr != tt.wantErr {
				t.Errorf("toolRead() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("toolRead() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test toolWrite
func TestToolWrite(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]interface{}
		wantErr bool
		setup   func(t *testing.T, path string)
		verify  func(t *testing.T, path string)
	}{
		{
			name: "create new file",
			args: map[string]interface{}{"path": "", "content": "hello world"},
			verify: func(t *testing.T, path string) {
				content, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("failed to read file: %v", err)
				}
				if string(content) != "hello world" {
					t.Errorf("content = %v, want hello world", string(content))
				}
			},
		},
		{
			name: "overwrite existing file",
			args: map[string]interface{}{"path": "", "content": "new content"},
			setup: func(t *testing.T, path string) {
				os.WriteFile(path, []byte("old content"), 0644)
			},
			verify: func(t *testing.T, path string) {
				content, _ := os.ReadFile(path)
				if string(content) != "new content" {
					t.Errorf("content = %v, want new content", string(content))
				}
			},
		},
		{
			name:    "invalid path type",
			args:    map[string]interface{}{"path": 123, "content": "test"},
			wantErr: true,
		},
		{
			name:    "invalid content type",
			args:    map[string]interface{}{"path": "test.txt", "content": 456},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.txt")
			if tt.args["path"] == "" {
				tt.args["path"] = path
			}
			if tt.setup != nil {
				tt.setup(t, path)
			}
			got, isErr := toolWrite(tt.args)
			if isErr != tt.wantErr {
				t.Errorf("toolWrite() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr && tt.verify != nil {
				tt.verify(t, path)
			}
		})
	}
}

// Test toolEdit
func TestToolEdit(t *testing.T) {
	tests := []struct {
		name    string
		content string
		args    map[string]interface{}
		want    string
		wantErr bool
	}{
		{
			name:    "single replace success",
			content: "hello world",
			args:    map[string]interface{}{"old": "world", "new": "golang"},
			want:    "hello golang",
			wantErr: false,
		},
		{
			name:    "all replace",
			content: "foo bar foo baz foo",
			args:    map[string]interface{}{"old": "foo", "new": "FOO", "all": true},
			want:    "FOO bar FOO baz FOO",
			wantErr: false,
		},
		{
			name:    "multiple matches without all",
			content: "foo bar foo",
			args:    map[string]interface{}{"old": "foo", "new": "FOO"},
			wantErr: true,
		},
		{
			name:    "no match found",
			content: "hello world",
			args:    map[string]interface{}{"old": "xyz", "new": "abc"},
			wantErr: true,
		},
		{
			name:    "invalid path type",
			content: "test",
			args:    map[string]interface{}{"path": 123, "old": "a", "new": "b"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.txt")
			os.WriteFile(path, []byte(tt.content), 0644)

			args := map[string]interface{}{"path": path}
			for k, v := range tt.args {
				args[k] = v
			}

			got, isErr := toolEdit(args)
			if isErr != tt.wantErr {
				t.Errorf("toolEdit() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr {
				content, _ := os.ReadFile(path)
				if string(content) != tt.want {
					t.Errorf("file content = %v, want %v", string(content), tt.want)
				}
			}
		})
	}
}

// Test toolGlob
func TestToolGlob(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		path     string
		setup    func(t *testing.T) string
		contains []string // expected files in result
	}{
		{
			name:    "standard glob",
			pattern: "*.go",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				os.WriteFile(filepath.Join(dir, "a.go"), []byte(""), 0644)
				os.WriteFile(filepath.Join(dir, "b.txt"), []byte(""), 0644)
				os.WriteFile(filepath.Join(dir, "c.go"), []byte(""), 0644)
				return dir
			},
			contains: []string{"a.go", "c.go"},
		},
		{
			name:    "recursive glob",
			pattern: "**/*.go",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				os.WriteFile(filepath.Join(dir, "root.go"), []byte(""), 0644)
				subdir := filepath.Join(dir, "subdir")
				os.MkdirAll(subdir, 0755)
				os.WriteFile(filepath.Join(subdir, "sub.go"), []byte(""), 0644)
				return dir
			},
			contains: []string{"root.go", "sub.go"},
		},
		{
			name:    "path + pattern",
			pattern: "*.go",
			path:    "src",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				srcDir := filepath.Join(dir, "src")
				os.MkdirAll(srcDir, 0755)
				os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(""), 0644)
				return dir
			},
			contains: []string{"main.go"},
		},
		{
			name:    "no matches",
			pattern: "*.xyz",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			contains: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := tt.setup(t)
			args := map[string]interface{}{
				"pattern": tt.pattern,
			}
			if tt.path != "" {
				args["path"] = filepath.Join(dir, tt.path)
			} else {
				args["path"] = dir
			}

			got, isErr := toolGlob(args)
			if isErr {
				t.Fatalf("toolGlob() unexpected error: %v", got)
			}

			for _, expected := range tt.contains {
				if !strings.Contains(got, expected) {
					t.Errorf("toolGlob() result missing %v, got: %v", expected, got)
				}
			}
		})
	}
}

// Test toolGrep
func TestToolGrep(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		path    string
		content map[string]string // filename -> content
		want    []string          // expected results
		wantErr bool
	}{
		{
			name:    "basic search",
			pattern: "func",
			content: map[string]string{
				"a.go": "func main() {}\nfunc helper() {}",
				"b.go": "var x = 1",
			},
			want: []string{"a.go:1:", "a.go:2:"},
		},
		{
			name:    "recursive search",
			pattern: "hello",
			path:    "**/*.txt",
			content: map[string]string{
				"a.txt":     "hello world",
				"sub/b.txt": "hello golang",
				"c.go":      "hello",
			},
			want: []string{"a.txt:", "sub/b.txt:"},
		},
		{
			name:    "limit 50 results",
			pattern: "line",
			path:    "*.txt",
			content: map[string]string{
				"big.txt": strings.Repeat("line\n", 100),
			},
			want: []string{}, // Just verify we get at least 1 result (the limit check is below)
		},
		{
			name:    "no matches",
			pattern: "xyz123",
			content: map[string]string{
				"a.go": "func main() {}",
			},
			want: []string{},
		},
		{
			name:    "invalid regex",
			pattern: "[invalid",
			content: map[string]string{
				"a.go": "test",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for filename, content := range tt.content {
				path := filepath.Join(dir, filename)
				os.MkdirAll(filepath.Dir(path), 0755)
				os.WriteFile(path, []byte(content), 0644)
			}

			args := map[string]interface{}{
				"pattern": tt.pattern,
				"path":    filepath.Join(dir, tt.path),
			}
			if tt.path == "" {
				args["path"] = filepath.Join(dir, "*.go")
			}

			got, isErr := toolGrep(args)
			if isErr != tt.wantErr {
				t.Errorf("toolGrep() error = %v, wantErr %v", isErr, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			lines := strings.Split(got, "\n")
			if len(lines) == 1 && lines[0] == "" {
				lines = []string{}
			}

			// Check for 50 result limit on the limit test case
			if tt.name == "limit 50 results" && len(lines) > 50 {
				t.Errorf("toolGrep() returned %d results, want max 50", len(lines))
			}

			for _, expected := range tt.want {
				found := false
				for _, line := range lines {
					if strings.Contains(line, expected) {
						found = true
						break
					}
				}
				if !found && len(tt.want) > 0 {
					t.Errorf("toolGrep() result missing %v, got: %v", expected, got)
				}
			}
		})
	}
}

// Test toolWebFetch
func TestToolWebFetch(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		args     map[string]interface{}
		maxLen   float64
		wantErr  bool
		contains string
	}{
		{
			name:     "fetch example.com",
			url:      "https://example.com",
			wantErr:  false,
			contains: "Example Domain",
		},
		{
			name:    "invalid URL format",
			url:     "not-a-url",
			wantErr: true,
		},
		{
			name:    "localhost blocked",
			url:     "http://localhost:8080",
			wantErr: true,
		},
		{
			name:    "127.0.0.1 blocked",
			url:     "http://127.0.0.1/secret",
			wantErr: true,
		},
		{
			name:    "invalid scheme (ftp)",
			url:     "ftp://example.com/file",
			wantErr: true,
		},
		{
			name:    "url must be string",
			url:     "",
			args:    map[string]interface{}{"url": 123},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var args map[string]interface{}
			if tt.args != nil {
				args = tt.args
			} else {
				args = map[string]interface{}{"url": tt.url}
			}
			if tt.maxLen > 0 {
				args["max_length"] = tt.maxLen
			}

			got, isErr := toolWebFetch(args)
			if isErr != tt.wantErr {
				t.Errorf("toolWebFetch() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr && tt.contains != "" {
				if !strings.Contains(got, tt.contains) {
					t.Errorf("toolWebFetch() = %v, want containing %v", got, tt.contains)
				}
			}
		})
	}
}

// Test toolWebSearch
func TestToolWebSearch(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		maxResults float64
		wantErr    bool
		wantEmpty  bool
	}{
		{
			name:      "valid search",
			query:     "golang programming",
			wantErr:   false,
			wantEmpty: false,
		},
		{
			name:    "empty query",
			query:   "",
			wantErr: true,
		},
		{
			name:       "with max_results",
			query:      "test",
			maxResults: 5,
			wantErr:    false,
			wantEmpty:  false,
		},
		{
			name:       "max_results over limit",
			query:      "test",
			maxResults: 50,
			wantErr:    false,
			wantEmpty:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := map[string]interface{}{
				"query": tt.query,
			}
			if tt.maxResults > 0 {
				args["max_results"] = tt.maxResults
			}

			got, isErr := toolWebSearch(args)
			if isErr != tt.wantErr {
				t.Errorf("toolWebSearch() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr && !tt.wantEmpty && got == "" {
				t.Errorf("toolWebSearch() returned empty result")
			}
			if !tt.wantErr && got != "" {
				// Verify it's valid JSON
				var results []SearchResult
				if err := json.Unmarshal([]byte(got), &results); err != nil {
					t.Errorf("toolWebSearch() returned invalid JSON: %v", err)
				}
				// Check max results limit
				expectedMax := 10
				if tt.maxResults > 0 && tt.maxResults < 20 {
					expectedMax = int(tt.maxResults)
				} else if tt.maxResults >= 20 {
					expectedMax = 20
				}
				if len(results) > expectedMax {
					t.Errorf("toolWebSearch() returned %d results, want max %d", len(results), expectedMax)
				}
			}
		})
	}
}

// Test isSafeURL
func TestIsSafeURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"example.com", "https://example.com", true},
		{"localhost", "http://localhost:8080", false},
		{"127.0.0.1", "http://127.0.0.1", false},
		{"192.168.x", "http://192.168.1.1", false},
		{"10.x", "http://10.0.0.1", false},
		{"172.x", "http://172.16.0.1", false},
		{"invalid", "not-a-url", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSafeURL(tt.url)
			if got != tt.want {
				t.Errorf("isSafeURL(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

// Test cleanHTML
func TestCleanHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"simple tag", "<b>bold</b>", "bold"},
		{"multiple tags", "<p>hello <b>world</b></p>", "hello world"},
		{"entities", "&amp;&lt;&gt;&quot;&#39;", "&<>\"'"},
		{"nbsp", "hello&nbsp;world", "hello world"},
		{"whitespace", "  hello   world  ", "hello world"},
		{"mixed", "<p>  hello &amp;  world  </p>", "hello & world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanHTML(tt.input)
			if got != tt.want {
				t.Errorf("cleanHTML(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// Test toolBash
func TestToolBash(t *testing.T) {
	tests := []struct {
		name     string
		cmd      string
		args     map[string]interface{}
		wantErr  bool
		contains string
	}{
		{
			name:     "echo command",
			cmd:      "echo hello",
			wantErr:  false,
			contains: "hello",
		},
		{
			name:    "invalid command",
			cmd:     "not_a_real_command_12345",
			wantErr: true,
		},
		{
			name:    "invalid cmd type",
			cmd:     "",
			args:    map[string]interface{}{"cmd": 123},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var args map[string]interface{}
			if tt.args != nil {
				args = tt.args
			} else {
				args = map[string]interface{}{"cmd": tt.cmd}
			}

			got, isErr := toolBash(args)
			if isErr != tt.wantErr {
				t.Errorf("toolBash() error = %v, wantErr %v, got = %v", isErr, tt.wantErr, got)
				return
			}
			if !tt.wantErr && tt.contains != "" {
				if !strings.Contains(got, tt.contains) {
					t.Errorf("toolBash() = %v, want containing %v", got, tt.contains)
				}
			}
		})
	}
}

// Test truncate
func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		maxLen int
		want   string
	}{
		{
			name:   "no truncation needed",
			s:      "hello",
			maxLen: 10,
			want:   "hello",
		},
		{
			name:   "truncation needed",
			s:      "hello world this is long",
			maxLen: 10,
			want:   "hello worl...",
		},
		{
			name:   "exact length",
			s:      "1234567890",
			maxLen: 10,
			want:   "1234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.s, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncate() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test renderMarkdown
func TestRenderMarkdown(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "single bold",
			s:    "this is **bold** text",
			want: "this is \033[1mbold\033[0m text",
		},
		{
			name: "multiple bold",
			s:    "**one** and **two**",
			want: "\033[1mone\033[0m and \033[1mtwo\033[0m",
		},
		{
			name: "no markdown",
			s:    "plain text",
			want: "plain text",
		},
		{
			name: "unclosed bold",
			s:    "**not closed",
			want: "**not closed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMarkdown(tt.s)
			if got != tt.want {
				t.Errorf("renderMarkdown() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Test getSeparator
func TestGetSeparator(t *testing.T) {
	sep := getSeparator()

	// Check that separator contains only ─ characters
	for _, r := range sep {
		if r != '─' {
			t.Errorf("getSeparator() contains non-separator character: %q", r)
			return
		}
	}

	// Check length is reasonable (at least 20)
	if len(sep) < 20 {
		t.Errorf("getSeparator() length = %d, want at least 20", len(sep))
	}
}
