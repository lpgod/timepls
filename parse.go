package timepls

import (
	"time"

	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/en"
)

type Time struct {
	time.Time
}

func Parse(input string) (Time, error) {
	w := when.New(nil)
	w.Add(en.All...)

	r, err := w.Parse(input, time.Now())
	if err != nil || r == nil {
		return Time{}, ErrParse
	}

	return Time{r.Time}, nil
}
