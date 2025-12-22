// Package main provides an HTTP server that logs all requests to a file and
// echoes query parameters back to the client.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	defaultLogFilePath = "/var/log/docker-lab-storage.log"
	defaultPort        = 8080
)

// logRequest writes a request log entry to the specified writer.
func logRequest(w io.Writer, r *http.Request) error {
	timestamp := time.Now().UTC().Format(time.RFC3339)
	path := r.URL.Path

	var logEntry string
	queryParams := r.URL.Query()
	if len(queryParams) == 0 {
		logEntry = fmt.Sprintf("%s %s\n", timestamp, path)
	} else {
		params := ""
		for key, values := range queryParams {
			for _, value := range values {
				params += fmt.Sprintf(" %s=%s", key, value)
			}
		}
		logEntry = fmt.Sprintf("%s %s%s\n", timestamp, path, params)
	}

	_, err := w.Write([]byte(logEntry))
	return err
}

// loggingMiddleware wraps an http.HandlerFunc and logs each request.
func loggingMiddleware(logWriter io.Writer, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := logRequest(logWriter, r); err != nil {
			log.Printf("Error logging request: %v", err)
		}
		next(w, r)
	}
}

// echoHandler responds with all query parameters from the HTTP request.
func echoHandler(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	if len(queryParams) == 0 {
		fmt.Fprintf(w, "No query parameters provided\n")
		return
	}

	fmt.Fprintf(w, "Echo - Query Parameters:\n")
	fmt.Fprintf(w, "========================\n\n")

	for key, values := range queryParams {
		for _, value := range values {
			fmt.Fprintf(w, "%s: %s\n", key, value)
		}
	}
}

// logHandler returns the contents of the log from the specified reader provider.
func logHandler(getLogReader func() (io.ReadCloser, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reader, err := getLogReader()
		if err != nil {
			http.Error(w, fmt.Sprintf("Error reading log file: %v", err), http.StatusInternalServerError)
			return
		}
		defer func() {
			if e := reader.Close(); e != nil {
				log.Printf("Error closing reader: %v", e)
			}
		}()

		w.Header().Set("Content-Type", "text/plain")
		if _, err := io.Copy(w, reader); err != nil {
			log.Printf("Error writing log file to response: %v", err)
		}
	}
}

func main() {
	var logFilePath string
	flag.StringVar(&logFilePath, "l", defaultLogFilePath, "Path to the log file")
	flag.Parse()

	logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer func() {
		if e := logFile.Close(); e != nil {
			log.Printf("Error closing log file: %v", e)
		}
	}()

	http.HandleFunc("/", loggingMiddleware(logFile, echoHandler))
	http.HandleFunc("/log", loggingMiddleware(
		logFile,
		logHandler(func() (io.ReadCloser, error) {
			return os.Open(logFilePath)
		},
		)))

	port := defaultPort
	log.Printf("Server starting on http://localhost:%d", port)
	log.Printf("Try: http://localhost:%d/?name=John&age=30", port)
	log.Printf("View logs at: http://localhost:%d/log", port)

	addr := fmt.Sprintf(":%d", port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
