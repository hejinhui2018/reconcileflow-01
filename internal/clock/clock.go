// Package clock abstracts time so that components whose behavior depends on the
// current time can be tested deterministically.
package clock

import "time"

// Clock returns the current time. Implementations must be safe for concurrent
// use.
type Clock interface {
	Now() time.Time
}

// System is a Clock backed by the wall clock.
type System struct{}

// Now returns the current wall-clock time.
func (System) Now() time.Time { return time.Now() }
