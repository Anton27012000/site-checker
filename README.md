# Site Checker

A concurrent HTTP website checker written in Go. The application checks website availability, limits the number of simultaneous HTTP requests, and reports response statuses and errors.

## Features

- Concurrent HTTP checks with a maximum of 3 simultaneous requests.
- Per-request timeout of 5 seconds.
- Context-based cancellation.
- HTTP response status reporting.
- Error handling for failed requests.
- Summary of successfully responding websites.
- Race-condition detection with Go's race detector.

## Project Structure

```text
site-checker/
├── cmd/
│   └── site-checker/
│       └── main.go
├── internal/
│   ├── checker/
│   │   ├── checker.go
│   │   └── result.go
│   └── cli/
│       └── cli.go
├── .gitignore
├── go.mod
└── README.md
```

### Architecture

The project follows a simple package-oriented structure:

- **cmd/site-checker** — application entry point and dependency initialization.
- **internal/checker** — HTTP requests, request timeouts, concurrency control, and result collection.
- **internal/cli** — terminal output and success statistics.

The checker uses a shared `http.Client`, a channel-based semaphore to limit concurrent requests, and `sync.WaitGroup` to coordinate goroutines.

## Requirements

- Go 1.26 or later.

## Getting Started

Clone the repository:

```bash
git clone https://github.com/Anton27012000/site-checker.git
cd site-checker
```

Run the application:

```bash
go run ./cmd/site-checker
```

Run with the race detector:

```bash
go run -race ./cmd/site-checker
```

Build the application:

```bash
go build ./...
```

## Example Output

```text
https://www.google.com - HTTP Status: 200
https://www.facebook.com - HTTP Status: 200
https://www.reddit.com - HTTP Status: 403
https://invalid.example - Error: ...
Successfully opened: 2/4
```

A website is considered successfully checked when the server returns an HTTP status code in the 2xx range.

## Technical Concepts

This project demonstrates practical Go concurrency and HTTP programming concepts:

- Goroutines
- Channels and buffered channels
- Semaphore-based concurrency control
- `sync.WaitGroup`
- `context.Context` and request timeouts
- HTTP client and response handling
- Race detection