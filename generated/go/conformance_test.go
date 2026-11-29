package ocpimodel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return root
}

func roundTrip[T any](t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var orig any
	if err := json.Unmarshal(raw, &orig); err != nil {
		t.Fatalf("unmarshal raw %s: %v", path, err)
	}
	var typed T
	if err := json.Unmarshal(raw, &typed); err != nil {
		t.Fatalf("unmarshal typed %s: %v", path, err)
	}
	encoded, err := json.Marshal(typed)
	if err != nil {
		t.Fatalf("marshal typed %s: %v", path, err)
	}
	var roundTripped any
	if err := json.Unmarshal(encoded, &roundTripped); err != nil {
		t.Fatalf("unmarshal encoded %s: %v", path, err)
	}
	if !reflect.DeepEqual(orig, roundTripped) {
		t.Fatalf("round-trip mismatch for %s:\norig: %s\ngot:  %s", filepath.Base(path), raw, encoded)
	}
}

func TestEventFixturesRoundTrip(t *testing.T) {
	root := repoRoot(t)
	roundTrip[TokenAuthorizeRequested](t, filepath.Join(root, "examples/events/token-authorize-requested.json"))
	roundTrip[TokenAuthorizeDecided](t, filepath.Join(root, "examples/events/token-authorize-decided.json"))
	roundTrip[SessionStarted](t, filepath.Join(root, "examples/events/session-started.json"))
	roundTrip[SessionUpdated](t, filepath.Join(root, "examples/events/session-updated.json"))
	roundTrip[SessionEnded](t, filepath.Join(root, "examples/events/session-ended.json"))
	roundTrip[CdrReceived](t, filepath.Join(root, "examples/events/cdr-received.json"))
	roundTrip[GrantChanged](t, filepath.Join(root, "examples/events/grant-changed.json"))
}

func TestParseEvent(t *testing.T) {
	root := repoRoot(t)
	files, err := filepath.Glob(filepath.Join(root, "examples/events/*.json"))
	if err != nil {
		t.Fatalf("glob events: %v", err)
	}
	if len(files) < 7 {
		t.Fatalf("expected at least 7 event fixtures, got %d", len(files))
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		ev, err := ParseEvent(raw)
		if err != nil {
			t.Fatalf("ParseEvent(%s): %v", filepath.Base(f), err)
		}
		if ev.GetEventType() == "" {
			t.Fatalf("empty GetEventType for %s", filepath.Base(f))
		}
	}
	if _, err := ParseEvent([]byte(`{"event_type":"Nope"}`)); err == nil {
		t.Fatal("expected error for unknown event_type")
	}
}

func TestOcpiFixturesRoundTrip(t *testing.T) {
	root := repoRoot(t)
	roundTrip[Session](t, filepath.Join(root, "examples/ocpi/session.json"))
	roundTrip[CDR](t, filepath.Join(root, "examples/ocpi/cdr-with-extension.json"))
}

func TestEventTypeDefaultIsWritten(t *testing.T) {
	ev := GrantChanged{
		EventId:       "e",
		SchemaVersion: "0.1.0",
		OccurredAt:    "2026-11-02T09:15:00Z",
		Producer:      "p",
		GrantId:       "g",
		SubjectRef:    "s",
		Purpose:       "x",
		Change:        ConsentChangeGRANTED,
		EffectiveAt:   "2026-11-02T10:00:00Z",
	}
	encoded, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal GrantChanged: %v", err)
	}
	if !strings.Contains(string(encoded), `"event_type":"GrantChanged"`) {
		t.Fatalf("expected event_type in %s", encoded)
	}
}
