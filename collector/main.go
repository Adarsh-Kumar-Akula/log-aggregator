package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const elasticURL = "http://localhost:9200/logs/_doc"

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

	data, err := json.Marshal(record)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode log"})
		return
	}

	// Send log to Elasticsearch
	resp, err := http.Post(elasticURL, "application/json", bytes.NewBuffer(data))
	if err != nil {
		log.Printf("Error sending to Elasticsearch: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send log to Elasticsearch"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Elasticsearch rejected log", "status": resp.Status})
		return
	}

	// Respond back
	c.JSON(http.StatusOK, gin.H{"status": "log indexed", "log": record})
}

func main() {
	log.Println("launching collector service")

	r := gin.Default()

	r.POST("/logs/ingest", ingestLog)

	r.Run(":8080")
}
