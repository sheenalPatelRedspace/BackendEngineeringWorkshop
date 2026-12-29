package stream

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/sheenalPatelRedspace/BackendEngineeringWorkshop/ch1-wikipedia/internal/stats"
)

// Recorder is what the stream needs: somewhere to record each event.
type Recorder interface {
	Record(change stats.RecentChange)
}

// ConsumeStream connects to the Wikimedia stream and reads it line by line.
// When the connection ends, fails, or sends nothing for idleTimeout, it waits
// retryDelay and connects again, until ctx is cancelled.
func ConsumeStream(ctx context.Context, url string, useragent string, rec Recorder, retryDelay, idleTimeout time.Duration) {
	for ctx.Err() == nil {
		err := readStream(ctx, url, useragent, rec, idleTimeout)
		if err != nil {
			log.Printf("Stream stopped, retrying: %v", err)
		} else {
			log.Println("Stream closed by server, retrying.")
		}

		// wait before connecting again
		time.Sleep(retryDelay)
	}
}

// readStream connects once and reads lines until the stream ends.
// If no line arrives for idleTimeout, it cancels the request so the read stops.
// It returns an error instead of stopping the program.
func readStream(parent context.Context, url string, useragent string, rec Recorder, idleTimeout time.Duration) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	idle := time.AfterFunc(idleTimeout, cancel)
	defer idle.Stop()

	//1. build the request in memory
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("User-Agent", useragent)

	//2. send actual request and fetch the response
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("status code %s", resp.Status)
	}

	//3. read the response
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		idle.Reset(idleTimeout)
		line := scanner.Text()
		if line != "" {
			if err := handleLine(line, rec); err != nil {
				log.Printf("Error parsing json: %v", err)
			}
		}
	}

	return scanner.Err()
}

// handleLine takes one line from the stream. If it is a data line, it parses the
// JSON and records the event.
func handleLine(line string, rec Recorder) error {
	change, ok, err := parseLine(line)
	if err != nil {
		return err
	}
	if ok {
		rec.Record(change)
	}
	return nil
}

// parseLine turns a data line into a RecentChange. ok is false for lines that
// are not data lines.
func parseLine(line string) (change stats.RecentChange, ok bool, err error) {
	if !strings.HasPrefix(line, "data:") {
		return change, false, nil
	}

	payload := strings.TrimPrefix(line, "data:")
	err = json.Unmarshal([]byte(payload), &change)
	if err != nil {
		return change, false, err
	}
	return change, true, nil
}
