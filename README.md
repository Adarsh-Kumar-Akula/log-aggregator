# Log Aggregator & Search Service

[![Go Version](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org/dl/)  
[![Build](https://img.shields.io/badge/Build-Passing-brightgreen.svg)]()  
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)  

A distributed **log aggregation and search system** built in **Golang**.  
It collects logs from multiple applications, processes them into structured data, and provides fast search capabilities using **Elasticsearch**.  

---

## Features

- Centralized **Log Collector** with REST API.  
- **Raw Log Processor** to convert raw lines into structured JSON.  
- Direct indexing of JSON logs into **Elasticsearch**.  
- Optional **PostgreSQL storage** for structured data.  
- **Search API** with filtering, pagination, and time-range queries.  

---

## Architecture


- **Services**: Any app sending logs.  
- **Processor**: Converts raw logs into structured JSON.  
- **Collector**: Ingests structured logs via REST.  
- **Elasticsearch**: Stores logs for fast querying.  
- **Search API**: Provides endpoints to retrieve and analyze logs.  

---

## Tech Stack

- **Language**: Golang  
- **Search Engine**: Elasticsearch 

---

## 📦 Installation & Setup

### Prerequisites
- [Go 1.22+](https://go.dev/dl/)  
- [Docker](https://docs.docker.com/get-docker/)  

### Steps

1. **Clone repo**  
   ```bash
   git clone https://github.com/your-username/log-aggregator.git
   cd log-aggregator


