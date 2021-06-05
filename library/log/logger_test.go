package log

import "testing"

func TestLogger_New(t *testing.T) {

	var err error
	l, err := New(false)

	if err != nil {
		t.Fatal(err)
	}
	l.Debug("test debug level")
}
