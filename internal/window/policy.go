package window

import (
	"fmt"
)

// ErrRestricted describes why a berthing is not allowed under a window.
type ErrRestricted struct {
	ZoneID string
	Reason string
}

// Error implements error.
func (e ErrRestricted) Error() string {
	return fmt.Sprintf("berthing restricted in zone %s: %s", e.ZoneID, e.Reason)
}

// Verdict checks draft and wind against the given weather window.
func Verdict(w Window, draftM float64, windSpeed int) error {
	if !w.Active {
		return ErrRestricted{ZoneID: w.ZoneID, Reason: "weather window is not active"}
	}
	if draftM > w.DraftLimitM {
		return ErrRestricted{ZoneID: w.ZoneID, Reason: fmt.Sprintf("draft %.1fm over limit %.1fm", draftM, w.DraftLimitM)}
	}
	if windSpeed > w.WindLimit {
		return ErrRestricted{ZoneID: w.ZoneID, Reason: fmt.Sprintf("wind %dkt over limit %dkt", windSpeed, w.WindLimit)}
	}
	return nil
}
