// Copyright (c) Harrison Jones <harrison@hhj.me>
// SPDX-License-Identifier: MIT

// Command immich-connection-test verifies connectivity to an Immich server
// using the immich-go-sdk.
//
// Usage:
//
//	go run main.go -server https://your-immich-server -api-key YOUR_API_KEY
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	immich "harrisonhjones.com/immich-go-sdk/v4/sdk"
)

func main() {
	serverURL := flag.String("server", "", "Immich server base URL (e.g. https://immich.example.com)")
	apiKey := flag.String("api-key", "", "Immich API key")
	flag.Parse()

	if *serverURL == "" {
		fmt.Fprintln(os.Stderr, "error: -server is required")
		flag.Usage()
		os.Exit(1)
	}

	cfg := immich.NewConfiguration()
	// The SDK appends "/api" to the server URL by default; override with the
	// full base path so we can point at any deployment layout.
	cfg.Servers = immich.ServerConfigurations{
		{URL: *serverURL + "/api"},
	}

	client := immich.NewAPIClient(cfg)

	// Build an authenticated context when an API key is provided.
	ctx := context.Background()
	if *apiKey != "" {
		ctx = context.WithValue(ctx, immich.ContextAPIKeys, map[string]immich.APIKey{
			"api_key": {Key: *apiKey},
		})
	}

	// ── Step 1: Ping (no auth required) ──────────────────────────────────────
	fmt.Printf("Pinging %s\n\n", *serverURL)
	ping, _, err := client.ServerAPI.PingServer(ctx).Execute()
	if err != nil {
		log.Fatalf("Ping failed: %v", err)
	}
	fmt.Printf("  Ping response: %s\n", ping.GetRes())

	// ── Step 2: Server version (no auth required) ─────────────────────────────
	version, _, err := client.ServerAPI.GetServerVersion(ctx).Execute()
	if err != nil {
		log.Fatalf("GetServerVersion failed: %v", err)
	}
	fmt.Printf("  Server version: %d.%d.%d\n",
		version.GetMajor(), version.GetMinor(), version.GetPatch())

	// ── Step 3: Authenticated call (requires API key) ─────────────────────────
	if *apiKey == "" {
		fmt.Println("\nNo API key provided; skipping authenticated checks.")
		return
	}

	about, _, err := client.ServerAPI.GetAboutInfo(ctx).Execute()
	if err != nil {
		log.Fatalf("GetAboutInfo failed (check your API key): %v", err)
	}
	fmt.Printf("  Server version (about): %s\n", about.GetVersion())
	fmt.Printf("  Node.js version:        %s\n", about.GetNodejs())

	fmt.Println("\nConnection test passed")
}
