package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type Result struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Status    string `json:"status"`
	Code      int    `json:"code"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type Poller struct {
	client *http.Client
}

func NewPoller(timeout time.Duration) *Poller {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Poller{client: &http.Client{Timeout: timeout}}
}

func (p *Poller) Check(ctx context.Context, endpoint Endpoint) Result {
	start := time.Now()
	result := Result{Name: endpoint.Name, URL: endpoint.URL}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.URL, nil)
	if err != nil {
		result.Status = "down"
		result.Error = "request setup failed"
		result.LatencyMS = time.Since(start).Milliseconds()
		return result
	}
	resp, err := p.client.Do(req)
	if err != nil {
		result.Status = "down"
		result.Error = shortError(err.Error())
		result.LatencyMS = time.Since(start).Milliseconds()
		return result
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
	result.Code = resp.StatusCode
	result.LatencyMS = time.Since(start).Milliseconds()
	if readErr != nil {
		result.Status = "down"
		result.Error = "read body failed"
		return result
	}
	result.Status = responseStatus(resp.StatusCode, body)
	return result
}

func responseStatus(code int, body []byte) string {
	if code < 200 || code >= 300 {
		return "down"
	}
	var payload struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		switch strings.ToLower(strings.TrimSpace(payload.Status)) {
		case "ok", "healthy", "up":
			return "ok"
		case "degraded", "warn", "warning":
			return "degraded"
		case "down", "unhealthy", "fail", "failed":
			return "down"
		}
	}
	return "ok"
}

func shortError(message string) string {
	if len(message) > 80 {
		return message[:80]
	}
	return message
}
