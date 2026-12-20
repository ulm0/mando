package can

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGuardDefaultDeny(t *testing.T) {
	g, err := NewGuard(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Allow(Frame{ID: 0x123}); !errors.Is(err, ErrDenied) {
		t.Fatalf("empty guard allowed a frame: %v", err)
	}
}

func TestGuardRateAndKind(t *testing.T) {
	g, err := NewGuard([]Rule{{ID: 0x123, MinInterval: 100 * time.Millisecond, Why: "test"}})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	g.now = func() time.Time { return now }
	if err := g.Allow(Frame{ID: 0x123}); err != nil {
		t.Fatal(err)
	}
	now = now.Add(50 * time.Millisecond)
	if err := g.Allow(Frame{ID: 0x123}); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("second send after 50ms: %v", err)
	}
	now = now.Add(60 * time.Millisecond)
	if err := g.Allow(Frame{ID: 0x123}); err != nil {
		t.Fatalf("send after 110ms: %v", err)
	}
	if err := g.Allow(Frame{ID: 0x123, Extended: true}); !errors.Is(err, ErrDenied) {
		t.Fatalf("extended id with the same number: %v", err)
	}
}

func TestGuardRejectsBadRules(t *testing.T) {
	bad := [][]Rule{
		{{ID: 1, MinInterval: time.Second}},                                                        // no why
		{{ID: 1, MinInterval: time.Millisecond, Why: "x"}},                                         // too fast
		{{ID: 1, MinInterval: time.Second, Why: "a"}, {ID: 1, MinInterval: time.Second, Why: "b"}}, // duplicate
	}
	for i, rules := range bad {
		if _, err := NewGuard(rules); err == nil {
			t.Fatalf("case %d accepted", i)
		}
	}
}

func TestLoadGuard(t *testing.T) {
	dir := t.TempDir()
	g, err := LoadGuard(filepath.Join(dir, "missing.json"))
	if err != nil || g.Len() != 0 {
		t.Fatalf("missing file: %v, %d rules", err, g.Len())
	}
	p := filepath.Join(dir, "tx.json")
	os.WriteFile(p, []byte(`{"rules":[{"id":291,"min_interval":"250ms","why":"test"}]}`), 0o600)
	g, err = LoadGuard(p)
	if err != nil || g.Len() != 1 {
		t.Fatalf("file: %v, %d rules", err, g.Len())
	}
}
