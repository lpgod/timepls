package timepls

import "errors"

var ErrInvalidZone = errors.New("timepls: invalid time zone")

var ErrParse = errors.New("timepls: unable to parse date/time")
