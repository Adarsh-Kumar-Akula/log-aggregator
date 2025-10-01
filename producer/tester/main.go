package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type LogDetails struct {
	RequestID string `json:"request_id"`
	Status    int    `json:"status"`
	Method    string `json:"method"`
	IP        string `json:"ip"`
}

type LogRecord struct {
	Timestamp time.Time  `json:"timestamp"`
	Level     string     `json:"level"`
	Path      string     `json:"path"`
	Details   LogDetails `json:"details"`
	Service   string     `json:"service"`
	Host      string     `json:"host"`
}

func parseRawLine(line, service, host string) (*LogRecord, error) {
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

func sendToCollector(record *LogRecord) error {
	data, _ := json.Marshal(record)

	resp, err := http.Post("http://localhost:8080/logs/ingest", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println("Sent log, status:", resp.Status)
	return nil
}

func main() {
	log.Println("launching producer service")
	file, err := os.Open("producer/tester/file.log")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		record, err := parseRawLine(line, "api-gateway", "server-01")
		if err != nil {
			fmt.Println("skip:", err)
			continue
		}
		_ = sendToCollector(record)
	}
}
