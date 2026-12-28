//go:build race

package mcp

import "time"

// The race detector slows everything down several times, and a shared CI machine more so.
const (
	// programStart is long enough for the program a test runs to have started, and to have
	// started its own child.
	programStart = 10 * time.Second
	// refuseLimit is how long refusing an oversized number may take.
	refuseLimit = 10 * time.Second
)
