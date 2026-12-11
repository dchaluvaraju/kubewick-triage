// The demo worker requires a queue endpoint at startup.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if os.Getenv("QUEUE_URL") == "" {
		const message = "startup: QUEUE_URL is required"
		fmt.Fprintln(os.Stderr, message)
		if err := os.WriteFile("/dev/termination-log", []byte(message), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(78)
	}
	for {
		time.Sleep(time.Minute)
	}
}
