package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Endpoint struct {
	Name string
	URL  string
}

func LoadEndpoints(path string) ([]Endpoint, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open endpoints: %w", err)
	}
	defer file.Close()

	var endpoints []Endpoint
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: expected name = url", lineNo)
		}
		name := strings.TrimSpace(parts[0])
		rawURL := strings.TrimSpace(parts[1])
		if name == "" || rawURL == "" {
			return nil, fmt.Errorf("line %d: name and url are required", lineNo)
		}
		if seen[name] {
			return nil, fmt.Errorf("line %d: duplicate endpoint %q", lineNo, name)
		}
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, fmt.Errorf("line %d: invalid http(s) url", lineNo)
		}
		seen[name] = true
		endpoints = append(endpoints, Endpoint{Name: name, URL: rawURL})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read endpoints: %w", err)
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints configured")
	}
	return endpoints, nil
}
