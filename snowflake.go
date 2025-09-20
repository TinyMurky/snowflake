// Package snowflake implement lock free
// generator that can generate snowflake
package snowflake

const (
	defaultEpoch int64 = 1288834974657
)

// SID implement snow flake id defined by twitter
type SID int64
