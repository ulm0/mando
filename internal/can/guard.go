package can

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// Rule allows one frame id to be sent, at most once per MinInterval. Every rule names why
// it exists, so the allow list reads as a list of features.
type Rule struct {
	ID          uint32        `json:"id"`
	Extended    bool          `json:"extended"`
	MinInterval time.Duration `json:"min_interval"`
	Why         string        `json:"why"`
}

// Guard is the only way a frame reaches the bus. The default is deny: with no rules
// (the shipped state) nothing is ever sent.
type Guard struct {
	mu    sync.Mutex
	rules map[key]Rule
	last  map[key]time.Time
	now   func() time.Time
}

type key struct {
	id  uint32
	ext bool
}

var (
	ErrDenied  = errors.New("can: id not in the allow list")
	ErrTooSoon = errors.New("can: id sent too recently")
)

// NewGuard builds a guard from rules. Each rule must say why and wait at least 10 ms.
func NewGuard(rules []Rule) (*Guard, error) {
	g := &Guard{rules: map[key]Rule{}, last: map[key]time.Time{}, now: time.Now}
	for _, r := range rules {
		if r.Why == "" {
			return nil, fmt.Errorf("can: rule for %X has no why", r.ID)
		}
		if r.MinInterval < 10*time.Millisecond {
			return nil, fmt.Errorf("can: rule for %X: min_interval under 10ms", r.ID)
		}
		k := key{r.ID, r.Extended}
		if _, dup := g.rules[k]; dup {
			return nil, fmt.Errorf("can: two rules for %X", r.ID)
		}
		g.rules[k] = r
	}
	return g, nil
}

// LoadGuard reads rules from a JSON file. A missing file means no rules: nothing is sent.
func LoadGuard(path string) (*Guard, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewGuard(nil)
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		Rules []struct {
			ID          uint32 `json:"id"`
			Extended    bool   `json:"extended"`
			MinInterval string `json:"min_interval"`
			Why         string `json:"why"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		return nil, fmt.Errorf("can: %s: %w", path, err)
	}
	rules := make([]Rule, 0, len(file.Rules))
	for _, r := range file.Rules {
		d, err := time.ParseDuration(r.MinInterval)
		if err != nil {
			return nil, fmt.Errorf("can: rule for %X: %w", r.ID, err)
		}
		rules = append(rules, Rule{ID: r.ID, Extended: r.Extended, MinInterval: d, Why: r.Why})
	}
	return NewGuard(rules)
}

// Allow says whether f may be sent now, and records the send if so.
func (g *Guard) Allow(f Frame) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	k := key{f.ID, f.Extended}
	r, ok := g.rules[k]
	if !ok {
		return ErrDenied
	}
	now := g.now()
	if t, ok := g.last[k]; ok && now.Sub(t) < r.MinInterval {
		return ErrTooSoon
	}
	g.last[k] = now
	return nil
}

// Len is the number of rules.
func (g *Guard) Len() int { return len(g.rules) }

// Writer sends frames through a guard.
type Writer struct {
	s *Socket
	g *Guard
}

// NewWriter pairs a socket with its guard.
func NewWriter(s *Socket, g *Guard) *Writer { return &Writer{s, g} }

// Send writes f if the guard allows it.
func (w *Writer) Send(f Frame) error {
	if err := w.g.Allow(f); err != nil {
		return err
	}
	return w.s.write(f)
}
