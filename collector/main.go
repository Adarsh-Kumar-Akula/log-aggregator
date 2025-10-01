package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type LogDetails struct {
	RequestID  string                 `json:"request_id"`
	Status     int                    `json:"status"`
	Method     string                 `json:"method"`
	IP         string                 `json:"ip"`
	UserAgent  string                 `json:"user-agent"`
	Headers    map[string]interface{} `json:"headers"`
	Parameters []map[string]string    `json:"parameters"`
	Body       string                 `json:"body"`
	Latency    string                 `json:"latency"`
}

type LogRecord struct {
	Timestamp time.Time  `json:"timestamp"`
	Level     string     `json:"level"`
	Path      string     `json:"path"`
	Details   LogDetails `json:"details"`
	Service   string     `json:"service"`
	Host      string     `json:"host"`
}

// Ingest endpoint: services send log lines as structurd JSON
func ingestLog(c *gin.Context) {
	var record LogRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid log format"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "log ingested", "record": record})
}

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

func main() {
	log.Println("launching collector service")

	r := gin.Default()

	r.POST("/logs/ingest", ingestLog)

	r.Run(":8080")
}
