package smtpbody

import (
	"strings"
	"testing"
)

func TestDotStuff(t *testing.T) {
	in := "hello\n.\nworld"
	out := Escape(in)
	parts := strings.Split(out, "\n")
	if len(parts) < 2 || parts[1] != ".." {
		t.Fatalf("%q", out)
	}
}
