# Demo 2 - Advanced Go Concepts

This demo focuses on two critical Go concepts for production applications:

## 1. Structured Logging with Logrus

Demonstrates how to set up professional logging using the `logrus` library:

- **Log Levels**: Info, Warn, Error, Debug, Fatal
- **Structured Logging**: JSON format for log aggregation systems
- **Custom Hooks**: Adding additional processing to log entries
- **Field Context**: Adding structured data to log messages

## 2. Go Channels

Comprehensive examples of Go's concurrency primitive:

- **Basic Channels**: Unbuffered channels for synchronous communication
- **Buffered Channels**: Asynchronous communication with capacity
- **Select Statement**: Non-blocking operations on multiple channels
- **Worker Pool Pattern**: Processing tasks with limited workers
- **Context Integration**: Cancellation and timeout handling

## Running the Demo

### Prerequisites

1. Install Go 1.25 or later
2. Install the logrus dependency:
   ```bash
   go mod tidy
   ```

### Running Demo 2

```bash
# Run demo2.go directly
go run demo2.go

# Or run the main2 function specifically
go run -c 'package main; import _ "demo2"; func main() { main2() }' demo2.go
```

### Expected Output

The demo will show:
- Structured JSON logs with different levels
- Channel communication examples
- Worker pool processing
- Context timeout handling

## Key Learning Points

### Logging Best Practices
- Use structured logging for production systems
- Include relevant context in log messages
- Use appropriate log levels
- Avoid Fatal in production (use Error instead)

### Channel Best Practices
- Always close channels when done
- Use buffered channels when you know the capacity
- Use select with default for non-blocking operations
- Use context for cancellation and timeouts
- Don't send on closed channels (will panic)

## Integration with Translation Service

These concepts are essential for building the translation service:

- **Logging**: Track message processing, errors, and performance
- **Channels**: Handle concurrent message processing, worker pools for translation tasks
- **Context**: Implement timeouts and cancellation for long-running operations

## Next Steps

After understanding these concepts, you can:
1. Add structured logging to the main translation service
2. Implement worker pools for concurrent message processing
3. Add context-based timeouts for external API calls
4. Build monitoring and observability features
