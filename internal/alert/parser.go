package alert

import (
	"encoding/json"
	"fmt"
	"os"
)

type Metrics struct {
	ErrorRate    string `json:"error_rate"`
	RequestRate  string `json:"request_rate"`
	P99LatencyMs int    `json""p99_latency_ms"`
}

type Alert struct {
	AlertName   string  `json:"alert_name"`
	Severity    string  `json:"severity"`
	Service     string  `json:"service"`
	Message     string  `json:"message"`
	Metrics     Metrics `json:"metrics"`
	Timestamp   string  `json:"timestamp"`
	GrafaneaURL string  `json:"grafana_url"`
}

func ParseFromFile(path string) (*Alert, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read the alert file: %w", err)
	}

	var alert Alert
	if err := json.Unmarshal(data, &alert); err != nil {
		return nil, fmt.Errorf("failed to parse the alert JSON: %w", err)
	}

	return &alert, nil
}

func (a *Alert) ToPrompt() string {
	return fmt.Sprintf(`You are an experienced SRE. Analyze this production alert and provide a concise incident response recommendation.
		Alert: %s
		Severity: %s
		Service: %s
		Message: %s
		Metrics:
		- Error Rate: %s
		- Request Rate: %s
		- P99 Latency: %dms
		Timestamp: %s

		Provide:
		1. Likely root cause (2-3 sentences)
		2. Immediate actions (numbered list, max 4)
		3. Escalation needed? (yes/no with reason)`,
		a.AlertName, a.Severity, a.Service, a.Message,
		a.Metrics.ErrorRate, a.Metrics.RequestRate, a.Metrics.P99LatencyMs,
		a.Timestamp,
	)
}
