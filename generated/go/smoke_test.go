package ocpimodel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestEndToEndChargingLifecycleSmoke walks a full roaming charging flow across all canonical
// event fixtures (authorize -> start -> update -> end -> CDR + consent grant) and verifies
// polymorphic decoding, cross-event correlation, monotonic session progression, and round-trip JSON.
func TestEndToEndChargingLifecycleSmoke(t *testing.T) {
	root := repoRoot(t)

	loadEvent := func(rel string) DomainEvent {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read fixture %s: %v", rel, err)
		}
		ev, err := ParseEvent(raw)
		if err != nil {
			t.Fatalf("ParseEvent(%s): %v", rel, err)
		}
		reencoded, err := json.Marshal(ev)
		if err != nil {
			t.Fatalf("marshal %s: %v", rel, err)
		}
		reparsed, err := ParseEvent(reencoded)
		if err != nil {
			t.Fatalf("re-parse %s: %v", rel, err)
		}
		if reparsed.GetEventType() != ev.GetEventType() {
			t.Fatalf("event_type drift on %s: got %q want %q", rel, reparsed.GetEventType(), ev.GetEventType())
		}
		return reparsed
	}

	authReq, ok := loadEvent("examples/events/token-authorize-requested.json").(TokenAuthorizeRequested)
	if !ok {
		t.Fatal("expected TokenAuthorizeRequested")
	}
	authDec, ok := loadEvent("examples/events/token-authorize-decided.json").(TokenAuthorizeDecided)
	if !ok {
		t.Fatal("expected TokenAuthorizeDecided")
	}
	started, ok := loadEvent("examples/events/session-started.json").(SessionStarted)
	if !ok {
		t.Fatal("expected SessionStarted")
	}
	updated, ok := loadEvent("examples/events/session-updated.json").(SessionUpdated)
	if !ok {
		t.Fatal("expected SessionUpdated")
	}
	ended, ok := loadEvent("examples/events/session-ended.json").(SessionEnded)
	if !ok {
		t.Fatal("expected SessionEnded")
	}
	cdrEv, ok := loadEvent("examples/events/cdr-received.json").(CdrReceived)
	if !ok {
		t.Fatal("expected CdrReceived")
	}
	grantEv, ok := loadEvent("examples/events/grant-changed.json").(GrantChanged)
	if !ok {
		t.Fatal("expected GrantChanged")
	}

	// Cross-event correlation invariants.
	if authReq.RequestId != authDec.RequestId {
		t.Fatalf("request_id mismatch: %q vs %q", authReq.RequestId, authDec.RequestId)
	}
	if authReq.CorrelationId == nil || grantEv.CorrelationId == nil || *authReq.CorrelationId != *grantEv.CorrelationId {
		t.Fatalf("correlation_id mismatch across lifecycle fixtures")
	}
	if started.Session.Id != updated.Session.Id || updated.Session.Id != ended.Session.Id {
		t.Fatalf("session.id mismatch across session lifecycle")
	}
	if cdrEv.Cdr.SessionId == nil || *cdrEv.Cdr.SessionId != ended.Session.Id {
		t.Fatalf("cdr.session_id mismatch: got %v want %q", cdrEv.Cdr.SessionId, ended.Session.Id)
	}
	if authReq.TokenUid != started.Session.CdrToken.Uid || authReq.TokenUid != cdrEv.Cdr.CdrToken.Uid {
		t.Fatalf("token UID mismatch across authorize, session, and CDR")
	}

	// Session state transition and monotonic energy progression.
	if started.Session.Status != SessionStatusACTIVE || ended.Session.Status != SessionStatusCOMPLETED {
		t.Fatalf("unexpected session status transition: %q -> %q", started.Session.Status, ended.Session.Status)
	}
	if !(started.Session.Kwh < updated.Session.Kwh && updated.Session.Kwh < ended.Session.Kwh) {
		t.Fatalf("expected strictly increasing session kWh: %.2f -> %.2f -> %.2f",
			started.Session.Kwh, updated.Session.Kwh, ended.Session.Kwh)
	}
	if ended.Session.Kwh != cdrEv.Cdr.TotalEnergy {
		t.Fatalf("session final kWh %.2f != CDR total_energy %.2f", ended.Session.Kwh, cdrEv.Cdr.TotalEnergy)
	}
	if len(cdrEv.Cdr.Extensions) == 0 {
		t.Fatal("expected CDR extensions namespace to survive end-to-end round-trip")
	}
}
