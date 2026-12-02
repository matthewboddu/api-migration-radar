// Each team that calls the API is a "consumer".
// Teams say who they are with the X-Consumer header.
package main

import (
	"net/http"
	"strings"
)

// consumerHeader is the header a team uses to say who it is.
const consumerHeader = "X-Consumer"

// unknownConsumer is used when a call has no X-Consumer header.
const unknownConsumer = "unknown"

// consumerOf returns the team name from a request.
// It trims spaces and makes the name lowercase, so "Billing" and
// " billing " count as the same team.
func consumerOf(r *http.Request) string {
	name := strings.ToLower(strings.TrimSpace(r.Header.Get(consumerHeader)))
	if name == "" {
		return unknownConsumer
	}
	return name
}