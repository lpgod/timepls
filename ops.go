package timepls

import "time"

func (t Time) InZone(zone string) (Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Time{}, ErrInvalidZone
	}
	return Time{t.In(loc)}, nil
}

func (t Time) StartOfDay() Time {
	y, m, d := t.Date()
	return Time{time.Date(y, m, d, 0, 0, 0, 0, t.Location())}
}

func (t Time) EndOfWeek() Time {
	weekday := int(t.Weekday())
	end := Time{t.AddDate(0, 0, 7-weekday)}.StartOfDay().Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	return Time{end}
}
