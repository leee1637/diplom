package id

import (
	"regexp"
	"testing"
)

func TestNewTable(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		got := New()
		if !uuid.MatchString(got) {
			t.Fatalf("invalid UUID %q", got)
		}
		if seen[got] {
			t.Fatalf("duplicate UUID %q", got)
		}
		seen[got] = true
	}
}
