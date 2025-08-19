package logger

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

type LogstashHook struct {
	host        string
	port        string
	serviceName string
}

type LogstashEntry struct {
	Timestamp   time.Time              `json:"@timestamp"`
	Level       string                 `json:"level"`
	Message     string                 `json:"message"`
	Service     string                 `json:"service"`
	Environment string                 `json:"environment"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
}

func NewLogstashHook(host, port, serviceName string) *LogstashHook {
	return &LogstashHook{
		host:        host,
		port:        port,
		serviceName: serviceName,
	}
}

func (hook *LogstashHook) Fire(entry *logrus.Entry) error {
	// Create logstash entry
	logEntry := LogstashEntry{
		Timestamp:   entry.Time,
		Level:       entry.Level.String(),
		Message:     entry.Message,
		Service:     hook.serviceName,
		Environment: getEnv("ENVIRONMENT", "development"),
		Fields:      make(map[string]interface{}),
	}

	// Add extra fields
	for k, v := range entry.Data {
		logEntry.Fields[k] = v
	}

	// Add logtype field for Logstash processing
	logEntry.Fields["logtype"] = "application"

	// Add service info to fields for Logstash filtering
	logEntry.Fields["service"] = hook.serviceName
	logEntry.Fields["environment"] = getEnv("ENVIRONMENT", "development")

	// Convert to JSON
	jsonData, err := json.Marshal(logEntry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	// Send to Logstash via TCP
	conn, err := net.DialTimeout("tcp", hook.host+":"+hook.port, 5*time.Second)
	if err != nil {
		// If Logstash is not available, just print to stdout
		fmt.Printf("Logstash unavailable, logging to stdout: %s\n", string(jsonData))
		return nil
	}
	defer conn.Close()

	// Send JSON data with newline
	_, err = conn.Write(append(jsonData, '\n'))
	if err != nil {
		return fmt.Errorf("failed to send log to Logstash: %w", err)
	}

	return nil
}

func (hook *LogstashHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func NewELKLogger() *logrus.Logger {
	logger := logrus.New()

	// Set JSON formatter for structured logging
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// Set log level
	logger.SetLevel(logrus.InfoLevel)

	// Add Logstash hook
	logstashHost := getEnv("LOGSTASH_HOST", "localhost")
	logstashPort := getEnv("LOGSTASH_PORT", "5002")
	serviceName := getEnv("SERVICE_NAME", "golang-elk-project")

	logstashHook := NewLogstashHook(logstashHost, logstashPort, serviceName)
	logger.AddHook(logstashHook)

	// Also log to stdout
	logger.SetOutput(os.Stdout)

	return logger
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
