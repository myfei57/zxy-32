package clock

import "time"

// Clock abstracts the current wall-clock time.
type Clock interface {
	Now() time.Time
}

// SystemClock returns the real current time.
type SystemClock struct{}

// Now implements Clock.
func (SystemClock) Now() time.Time { return time.Now() }

// Default is the clock used by services unless overridden.
var Default Clock = SystemClock{}

// Now returns the current time from the default clock.
func Now() time.Time { return Default.Now() }
