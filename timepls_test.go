package timepls

import "testing"

func TestParse(t *testing.T) {
	tm, err := Parse("tomorrow at 5pm")
	if err != nil {
		t.Fatal(err)
	}

	if tm.StringShort() == "" {
		t.Error("expected non-empty")
	}
}
