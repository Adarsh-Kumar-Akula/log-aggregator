package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Parse log line (tab separated + JSON blob)
func parseLogLine(line, service, host string) (*LogRecord, error) {
	parts := strings.SplitN(line, "\t", 4)
	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid log format: %s", line)
	}

	timestamp, err := time.Parse(time.RFC3339, parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp: %v", err)
	}

	var details LogDetails
	if err := json.Unmarshal([]byte(parts[3]), &details); err != nil {
		return nil, fmt.Errorf("invalid JSON details: %v", err)
	}

	return &LogRecord{
		Timestamp: timestamp,
		Level:     parts[1],
		Path:      parts[2],
		Details:   details,
		Service:   service,
		Host:      host,
	}, nil
}
