// lib_2_snippet.go generates VSCode snippets from Go files stored under lib.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// snippetSpec represents metadata plus snippet body extracted from one Go source file.
type snippetSpec struct {
	Title       string
	Prefix      string
	Description string
	Body        []string
	Path        string
}

// snippetEntry models the VSCode snippet JSON entry.
type snippetEntry struct {
	Prefix      string   `json:"prefix"`
	Body        []string `json:"body"`
	Description string   `json:"description,omitempty"`
	Scope       string   `json:"scope,omitempty"`
}

var (
	errMissingTitle  = errors.New("missing // @ title declaration")
	errMissingPrefix = errors.New("missing // @ prefix declaration")
	errMissingDesc   = errors.New("missing // @ desc declaration")
	errEmptyBody     = errors.New("snippet body is empty")
)

func main() {
	var (
		libDir  string
		outPath string
		scope   string
		verbose bool
	)

	flag.StringVar(&libDir, "lib", "lib", "path to snippet source directory")
	flag.StringVar(&outPath, "out", filepath.Join(".vscode", "lib.code-snippets"), "path to output snippet file")
	flag.StringVar(&scope, "scope", "go", "VSCode snippet scope")
	flag.BoolVar(&verbose, "v", false, "enable verbose logging")
	flag.Parse()

	specs, err := collectSpecs(libDir)
	if err != nil {
		fatalf(err.Error())
	}

	snippets := make(map[string]snippetEntry, len(specs))
	for _, spec := range specs {
		if _, exists := snippets[spec.Title]; exists {
			fatalf("duplicate snippet title detected: %s", spec.Title)
		}

		entry := snippetEntry{
			Prefix: spec.Prefix,
			Body:   spec.Body,
		}

		if spec.Description != "" {
			entry.Description = spec.Description
		}
		if scope != "" {
			entry.Scope = scope
		}

		snippets[spec.Title] = entry

		if verbose {
			fmt.Fprintf(os.Stderr, "collected snippet %q from %s\n", spec.Title, spec.Path)
		}
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fatalf("failed to prepare output directory: %v", err)
	}

	payload, err := json.MarshalIndent(snippets, "", "  ")
	if err != nil {
		fatalf("failed to marshal snippets: %v", err)
	}

	payload = append(payload, '\n')

	if err := os.WriteFile(outPath, payload, 0o644); err != nil {
		fatalf("failed to write snippet file: %v", err)
	}

	fmt.Printf("wrote %d snippet(s) to %s\n", len(snippets), outPath)
}

// collectSpecs walks the lib tree and gathers Go files eligible for snippets.
func collectSpecs(libDir string) ([]snippetSpec, error) {
	var specs []snippetSpec

	err := filepath.WalkDir(libDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		spec, err := parseGoFile(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		specs = append(specs, spec)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return specs, nil
}

// parseGoFile parses a Go file, extracting snippet metadata and body.
func parseGoFile(path string) (snippetSpec, error) {
	f, err := os.Open(path)
	if err != nil {
		return snippetSpec{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return snippetSpec{}, err
	}

	var (
		title      string
		prefix     string
		desc       string
		startIndex = -1
		endIndex   = -1
	)

	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "// @ title:"):
			if title != "" {
				return snippetSpec{}, fmt.Errorf("duplicate // @ title declaration")
			}
			title = strings.TrimSpace(strings.TrimPrefix(trimmed, "// @ title:"))
		case strings.HasPrefix(trimmed, "// @ prefix:"):
			if prefix != "" {
				return snippetSpec{}, fmt.Errorf("duplicate // @ prefix declaration")
			}
			prefix = strings.TrimSpace(strings.TrimPrefix(trimmed, "// @ prefix:"))
		case strings.HasPrefix(trimmed, "// @ desc:"):
			if desc != "" {
				return snippetSpec{}, fmt.Errorf("duplicate // @ desc declaration")
			}
			desc = strings.TrimSpace(strings.TrimPrefix(trimmed, "// @ desc:"))
		case trimmed == "// @ snippet_start":
			if startIndex >= 0 {
				return snippetSpec{}, fmt.Errorf("multiple // @ snippet_start markers")
			}
			startIndex = idx
		case trimmed == "// @ snippet_end":
			if endIndex >= 0 {
				return snippetSpec{}, fmt.Errorf("multiple // @ snippet_end markers")
			}
			endIndex = idx
		}
	}

	if title == "" {
		return snippetSpec{}, errMissingTitle
	}
	if prefix == "" {
		return snippetSpec{}, errMissingPrefix
	}
	if desc == "" {
		return snippetSpec{}, errMissingDesc
	}

	bodyLines, err := extractBody(lines, startIndex, endIndex)
	if err != nil {
		return snippetSpec{}, err
	}
	if len(bodyLines) == 0 {
		return snippetSpec{}, errEmptyBody
	}

	spec := snippetSpec{
		Title:       title,
		Prefix:      prefix,
		Description: desc,
		Body:        bodyLines,
		Path:        path,
	}
	return spec, nil
}

// extractBody returns the snippet body while ignoring metadata and package/import declarations.
func extractBody(lines []string, start, end int) ([]string, error) {
	if start >= 0 {
		if end <= start {
			return nil, fmt.Errorf("// @ snippet_end must appear after // @ snippet_start")
		}
		section := append([]string(nil), lines[start+1:end]...)
		section = trimBlankLines(section)
		section = filterMetadata(section)
		return section, nil
	}

	body := make([]string, 0, len(lines))
	skippingImport := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "// @"):
			continue
		case strings.HasPrefix(trimmed, "package "):
			continue
		case strings.HasPrefix(trimmed, "import "):
			if strings.HasSuffix(trimmed, "(") || trimmed == "import (" {
				skippingImport = true
			}
			continue
		case skippingImport:
			if trimmed == ")" {
				skippingImport = false
			}
			continue
		}
		body = append(body, line)
	}

	body = trimBlankLines(body)
	body = filterMetadata(body)
	return body, nil
}

// trimBlankLines removes leading and trailing blank lines.
func trimBlankLines(lines []string) []string {
	start := 0
	end := len(lines)

	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return append([]string(nil), lines[start:end]...)
}

// filterMetadata removes metadata comment lines from the snippet body.
func filterMetadata(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "// @") {
			continue
		}
		result = append(result, line)
	}
	return result
}

// fatalf prints an error message and exits immediately.
func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
