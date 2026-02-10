package timepls

import (
	"fmt"
	"time"
)

func (t Time) StringShort() string {
	return t.Format("Jan _2, 3:04pm")
}

func (t Time) StringLong() string {
	return t.Format("Monday, January 2 2006 15:04:05 (MST)")
}

func (t Time) Relative() string {
	diff := time.Since(t.Time)
	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(diff.Minutes()))
	case diff < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(diff.Hours()))
	default:
		return fmt.Sprintf("%d days ago", int(diff.Hours()/24))
	}
}
