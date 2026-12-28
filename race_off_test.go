//go:build !race

package mcp

import "time"

// See race_on_test.go.
const (
	programStart = 2 * time.Second
	refuseLimit  = 2 * time.Second
)
