package store

import (
	"path/filepath"
	"testing"
)

func TestDeleteIPRemovesItsRegisteredRules(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil { t.Fatal(err) }
	defer s.Close()

	if err := s.CreateGame("Example Game", "example-game"); err != nil { t.Fatal(err) }
	if err := s.RegisterIP("198.51.100.8"); err != nil { t.Fatal(err) }
	if err := s.CreateRule(Rule{GameID:1, Domain:"example.net", RecordType:"A", Action:"override", Value:"203.0.113.8", Scope:"registered", ClientIP:"198.51.100.8", TTL:60, Enabled:true}); err != nil { t.Fatal(err) }

	before, rules, err := s.ConfigSnapshot()
	if err != nil { t.Fatal(err) }
	if len(rules) != 1 { t.Fatalf("want 1 rule, got %d", len(rules)) }

	if err := s.DeleteIP("198.51.100.8"); err != nil { t.Fatal(err) }
	after, rules, err := s.ConfigSnapshot()
	if err != nil { t.Fatal(err) }
	if len(rules) != 0 { t.Fatalf("want 0 rules after IP removal, got %d", len(rules)) }
	if after <= before { t.Fatalf("config version was not incremented: %d -> %d", before, after) }

	dashboard, err := s.Dashboard()
	if err != nil { t.Fatal(err) }
	if len(dashboard.IPs) != 0 { t.Fatalf("IP list not empty after delete: %#v", dashboard.IPs) }
}
