package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/stripe/stripe-cli/pkg/cmd"
	"github.com/stripe/stripe-cli/pkg/stripe"
)

func main() {
	ctx := context.Background()

	// Initialize Sentry for AI Agent Monitoring
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              os.Getenv("SENTRY_DSN"), // Set SENTRY_DSN environment variable
		TracesSampleRate: 1.0,                    // Required for AI monitoring
		SendDefaultPII:  true,                    // Add data like inputs and responses
	})
	if err != nil {
		// Log error but continue
		fmt.Fprintf(os.Stderr, "Failed to initialize Sentry: %v\n", err)
	}
	defer sentry.Flush(2 * time.Second)

	if stripe.TelemetryOptedOut(os.Getenv("STRIPE_CLI_TELEMETRY_OPTOUT")) || stripe.TelemetryOptedOut(os.Getenv("DO_NOT_TRACK")) {
		// Proceed without the telemetry client if client opted out.
		cmd.Execute(ctx)
	} else {
		// Set up the telemetry client and add it to the context
		httpClient := &http.Client{
			Timeout: time.Second * 3,
		}
		telemetryClient := &stripe.AnalyticsTelemetryClient{HTTPClient: httpClient}
		contextWithTelemetry := stripe.WithTelemetryClient(ctx, telemetryClient)

		cmd.Execute(contextWithTelemetry)

		// Wait for all telemetry calls to finish before existing the process
		telemetryClient.Wait()
	}
}
