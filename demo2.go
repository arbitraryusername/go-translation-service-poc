// Translation Service Demo 2 - Advanced Go Concepts
//
// This demo focuses on two critical Go concepts for production applications:
//
// 1. STRUCTURED LOGGING: Using logrus for professional logging with different levels
// 2. CHANNELS: Go's powerful concurrency primitive for communication between goroutines
//
// These concepts are essential for building scalable, maintainable Go applications.
package main

import (
	"context"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

// LoggerSetup demonstrates how to configure logrus for production use.
// This shows different logging levels, formatting options, and best practices.
func LoggerSetup() *logrus.Logger {
	// Create a new logger instance
	logger := logrus.New()

	// Set the log level. In production, this would come from environment variables
	// Available levels: Trace, Debug, Info, Warn, Error, Fatal, Panic
	logger.SetLevel(logrus.InfoLevel)

	// Set the formatter to JSON for structured logging
	// This makes logs easy to parse by log aggregation systems like ELK, Splunk, etc.
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339, // Use RFC3339 format for timestamps
		FieldMap: logrus.FieldMap{
			"msg": "message", // Rename 'msg' field to 'message' for clarity
		},
	})

	// Set the output destination
	// In production, you might want to write to a file or send to a log service
	logger.SetOutput(os.Stdout)

	// Add hooks for additional functionality (e.g., sending errors to external services)
	// This is a simple example - in production you might add Sentry, DataDog, etc.
	logger.AddHook(&LogHook{})

	return logger
}

// LogHook is a custom hook that demonstrates how to add additional processing to logs
type LogHook struct{}

// Levels returns which log levels this hook should fire for
func (hook *LogHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// Fire is called when a log entry is created
func (hook *LogHook) Fire(entry *logrus.Entry) error {
	// In a real application, you might:
	// - Send critical errors to an alerting system
	// - Add additional metadata
	// - Write to multiple outputs
	// - Perform rate limiting

	// For this demo, we'll just add a custom field
	entry.Data["processed_by"] = "custom_hook"
	return nil
}

// LoggingExamples demonstrates different logging levels and patterns
func LoggingExamples(logger *logrus.Logger) {
	logger.Info("=== LOGGING EXAMPLES ===")

	// INFO level - General information about program execution
	logger.Info("Application started successfully")
	logger.WithFields(logrus.Fields{
		"version": "1.0.0",
		"build":   "2024-01-15",
		"env":     "development",
	}).Info("Application metadata")

	// WARN level - Something unexpected happened, but the program can continue
	logger.Warn("Configuration file not found, using defaults")
	logger.WithFields(logrus.Fields{
		"file":     "config.json",
		"fallback": "default_config.json",
	}).Warn("Using fallback configuration")

	// ERROR level - Something went wrong, but the program can recover
	logger.Error("Failed to connect to database")
	logger.WithFields(logrus.Fields{
		"host":     "localhost:5432",
		"database": "translation_service",
		"error":    "connection timeout",
	}).Error("Database connection failed")

	// DEBUG level - Detailed information for debugging
	logger.Debug("Processing message with ID: 12345")
	logger.WithFields(logrus.Fields{
		"message_id": "12345",
		"type":       "CustomerProfile",
		"version":    "v1.0",
		"size":       "1024 bytes",
	}).Debug("Message processing details")

	// Note: Fatal level calls os.Exit(1) and terminates the program
	// In production, you'd rarely use Fatal - instead log Error and handle gracefully
	logger.WithFields(logrus.Fields{
		"component": "database",
		"error":     "cannot establish connection",
	}).Error("Critical system failure - would normally shut down")
}

// ChannelExamples demonstrates Go channels - the core of Go's concurrency model
// Channels are typed conduits through which you can send and receive values
func ChannelExamples(logger *logrus.Logger) {
	logger.Info("=== CHANNEL EXAMPLES ===")

	// 1. Basic Channel Operations
	logger.Info("--- Basic Channel Operations ---")

	// Create a channel that can send/receive strings
	// The 'make' function creates a channel
	// Channels are unbuffered by default (synchronous)
	messageChannel := make(chan string)

	// Start a goroutine to send a message
	go func() {
		logger.Debug("Goroutine: Sending message to channel")
		messageChannel <- "Hello from goroutine!"
		logger.Debug("Goroutine: Message sent successfully")
	}()

	// Receive the message from the channel
	// This operation blocks until a message is available
	message := <-messageChannel
	logger.WithFields(logrus.Fields{
		"received_message": message,
	}).Info("Main: Received message from channel")

	// 2. Buffered Channels
	logger.Info("--- Buffered Channels ---")

	// Create a buffered channel that can hold 3 messages
	// Buffered channels are asynchronous up to their capacity
	bufferedChannel := make(chan string, 3)

	// Send multiple messages without blocking (up to buffer size)
	bufferedChannel <- "Message 1"
	bufferedChannel <- "Message 2"
	bufferedChannel <- "Message 3"
	logger.Info("Sent 3 messages to buffered channel")

	// Receive all messages
	for i := 1; i <= 3; i++ {
		msg := <-bufferedChannel
		logger.WithFields(logrus.Fields{
			"message_number": i,
			"content":        msg,
		}).Info("Received message from buffered channel")
	}

	// 3. Select Statement - Non-blocking Channel Operations
	logger.Info("--- Select Statement ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// Start goroutines to send messages after different delays
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "Message from channel 1"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "Message from channel 2"
	}()

	// Select allows non-blocking operations on multiple channels
	// It will execute the first case that's ready
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			logger.WithFields(logrus.Fields{
				"source":  "channel_1",
				"message": msg1,
			}).Info("Received message from channel 1")
		case msg2 := <-ch2:
			logger.WithFields(logrus.Fields{
				"source":  "channel_2",
				"message": msg2,
			}).Info("Received message from channel 2")
		case <-time.After(3 * time.Second):
			logger.Warn("Timeout waiting for messages")
		}
	}

	// 4. Worker Pool Pattern
	logger.Info("--- Worker Pool Pattern ---")
	WorkerPoolExample(logger)
}

// WorkerPoolExample demonstrates the worker pool pattern using channels
// This is useful for processing a large number of tasks with a limited number of workers
func WorkerPoolExample(logger *logrus.Logger) {
	// Number of workers
	numWorkers := 3
	// Number of jobs to process
	numJobs := 10

	// Create channels for jobs and results
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results, logger)
	}

	// Send jobs to the jobs channel
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // Close the channel to signal no more jobs

	// Collect results
	for a := 1; a <= numJobs; a++ {
		result := <-results
		logger.WithFields(logrus.Fields{
			"result": result,
		}).Info("Worker pool: Received result")
	}
}

// worker processes jobs from the jobs channel and sends results to the results channel
func worker(id int, jobs <-chan int, results chan<- int, logger *logrus.Logger) {
	for job := range jobs {
		logger.WithFields(logrus.Fields{
			"worker_id": id,
			"job":       job,
		}).Debug("Worker: Processing job")

		// Simulate work
		time.Sleep(100 * time.Millisecond)

		// Send result back
		results <- job * 2
		logger.WithFields(logrus.Fields{
			"worker_id": id,
			"job":       job,
			"result":    job * 2,
		}).Debug("Worker: Completed job")
	}
}

// ContextExample demonstrates using context with channels for cancellation
func ContextExample(logger *logrus.Logger) {
	logger.Info("--- Context with Channels ---")

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Create a channel for results
	resultChan := make(chan string, 1)

	// Start a goroutine that might take longer than the timeout
	go func() {
		logger.Debug("Context: Starting long-running task")
		time.Sleep(3 * time.Second) // This will exceed the timeout
		resultChan <- "Task completed"
	}()

	// Wait for either the result or context cancellation
	select {
	case result := <-resultChan:
		logger.WithFields(logrus.Fields{
			"result": result,
		}).Info("Context: Task completed successfully")
	case <-ctx.Done():
		logger.WithFields(logrus.Fields{
			"error": ctx.Err(),
		}).Warn("Context: Task cancelled due to timeout")
	}
}

func main() {
	// Set up structured logging
	logger := LoggerSetup()

	// Add some context to all logs from this session
	logger = logger.WithFields(logrus.Fields{
		"service": "translation_service",
		"demo":    "demo2",
		"version": "1.0.0",
	}).Logger

	logger.Info("Starting Translation Service Demo 2")

	// Demonstrate logging examples
	LoggingExamples(logger)

	// Demonstrate channel examples
	ChannelExamples(logger)

	// Demonstrate context with channels
	ContextExample(logger)

	logger.Info("Demo 2 completed successfully")
}
