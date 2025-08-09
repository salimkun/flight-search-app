# Flight Search App

## Overview

The Flight Search App is a microservices-based application built using the Fiber framework in Go. It consists of two main services: the Main Service and the Provider Service. The Main Service exposes a REST API for initiating flight searches and streams real-time results to clients using Server-Sent Events (SSE). The Provider Service simulates a flight API call and processes flight search requests from a Redis stream.

## Architecture

- **Main Service**: 
  - Exposes a REST API endpoint for flight searches.
  - Publishes search requests to a Redis stream.
  - Subscribes to results from the Redis stream and streams them to clients via SSE.

- **Provider Service**: 
  - Consumes messages from the Redis stream.
  - Simulates fetching flight data and publishes results back to the stream.

- **Redis**: 
  - Acts as the message broker for communication between the Main Service and the Provider Service.

## Prerequisites

- Docker
- Docker Compose

## Setup Instructions

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd flight-search-app
   ```

2. **Build and run the services**:
   Use Docker Compose to build and run the services along with Redis.
   ```bash
   docker-compose up --build
   ```

3. **Access the Main Service**:
   The Main Service will be available at `http://localhost:3000`. You can initiate a flight search by sending a POST request to the `/search` endpoint.

4. **Streaming Results**:
   To receive real-time flight search results, connect to the SSE endpoint at `http://localhost:3000/results`.

## Endpoints

- **POST /search**: Initiates a flight search.
- **GET /results**: Streams real-time flight search results.

## Project Structure

```
flight-search-app
├── main-service
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── handlers
│   │   └── flight_search.go
│   ├── models
│   │   └── flight.go
│   ├── utils
│   │   └── redis.go
│   └── Dockerfile
├── provider-service
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── handlers
│   │   └── flight_provider.go
│   ├── models
│   │   └── flight.go
│   ├── utils
│   │   └── redis.go
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

## License

This project is licensed under the MIT License. See the LICENSE file for details.