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

	// Cross-event correlation invariants across all seven lifecycle events.
	if authReq.RequestId != authDec.RequestId {
		t.Fatalf("request_id mismatch: %q vs %q", authReq.RequestId, authDec.RequestId)
	}
	if authReq.CorrelationId == nil || *authReq.CorrelationId == "" {
		t.Fatal("expected non-empty correlation_id on TokenAuthorizeRequested")
	}
	wantCorr := *authReq.CorrelationId
	for name, cid := range map[string]*string{
		"TokenAuthorizeDecided": authDec.CorrelationId,
		"SessionStarted":        started.CorrelationId,
		"SessionUpdated":        updated.CorrelationId,
		"SessionEnded":          ended.CorrelationId,
		"CdrReceived":           cdrEv.CorrelationId,
		"GrantChanged":          grantEv.CorrelationId,
	} {
		if cid == nil || *cid != wantCorr {
			t.Fatalf("correlation_id mismatch on %s: got %v want %q", name, cid, wantCorr)
		}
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
	if authReq.LocationReferences == nil ||
		authReq.LocationReferences.LocationId != started.Session.LocationId ||
		started.Session.LocationId != cdrEv.Cdr.CdrLocation.Id {
		t.Fatalf("location_id mismatch across authorize, session, and CDR")
	}

	// Session state transition, timestamps, and monotonic energy progression.
	if started.Session.Status != SessionStatusACTIVE ||
		updated.Session.Status != SessionStatusACTIVE ||
		ended.Session.Status != SessionStatusCOMPLETED {
		t.Fatalf("unexpected session status transition: %q -> %q -> %q",
			started.Session.Status, updated.Session.Status, ended.Session.Status)
	}
	if ended.Session.EndDateTime == nil || *ended.Session.EndDateTime != cdrEv.Cdr.EndDateTime {
		t.Fatalf("session end_date_time %v != CDR end_date_time %q", ended.Session.EndDateTime, cdrEv.Cdr.EndDateTime)
	}
	if !(started.Session.Kwh < updated.Session.Kwh && updated.Session.Kwh < ended.Session.Kwh) {
		t.Fatalf("expected strictly increasing session kWh: %.2f -> %.2f -> %.2f",
			started.Session.Kwh, updated.Session.Kwh, ended.Session.Kwh)
	}
	if ended.Session.Kwh != cdrEv.Cdr.TotalEnergy {
		t.Fatalf("session final kWh %.2f != CDR total_energy %.2f", ended.Session.Kwh, cdrEv.Cdr.TotalEnergy)
	}
	if _, ok := cdrEv.Cdr.Extensions["oicp"]; !ok {
		t.Fatal("expected CDR oicp extensions namespace to survive end-to-end round-trip")
	}
}

// TestEndToEndEventEnvelopeAndErrorPathsSmoke verifies default event_type marshaling
// across all seven domain events and ParseEvent rejection of malformed envelopes/payloads.
func TestEndToEndEventEnvelopeAndErrorPathsSmoke(t *testing.T) {
	defaults := []struct {
		wantType string
		event    DomainEvent
	}{
		{"CdrReceived", CdrReceived{EventId: "e-cdr"}},
		{"GrantChanged", GrantChanged{EventId: "e-grant"}},
		{"SessionEnded", SessionEnded{EventId: "e-end"}},
		{"SessionStarted", SessionStarted{EventId: "e-start"}},
		{"SessionUpdated", SessionUpdated{EventId: "e-upd"}},
		{"TokenAuthorizeDecided", TokenAuthorizeDecided{EventId: "e-dec"}},
		{"TokenAuthorizeRequested", TokenAuthorizeRequested{EventId: "e-req"}},
	}

	for _, tc := range defaults {
		raw, err := json.Marshal(tc.event)
		if err != nil {
			t.Fatalf("marshal %s: %v", tc.wantType, err)
		}
		parsed, err := ParseEvent(raw)
		if err != nil {
			t.Fatalf("ParseEvent(%s): %v", tc.wantType, err)
		}
		if parsed.GetEventType() != tc.wantType {
			t.Fatalf("default event_type mismatch: got %q want %q", parsed.GetEventType(), tc.wantType)
		}
	}

	malformed := []struct {
		name    string
		payload string
	}{
		{"invalid_json", `{not-json`},
		{"unknown_type", `{"event_type":"UnknownEvent"}`},
		{"bad_CdrReceived", `{"event_type":"CdrReceived","event_id":123}`},
		{"bad_GrantChanged", `{"event_type":"GrantChanged","event_id":123}`},
		{"bad_SessionEnded", `{"event_type":"SessionEnded","event_id":123}`},
		{"bad_SessionStarted", `{"event_type":"SessionStarted","event_id":123}`},
		{"bad_SessionUpdated", `{"event_type":"SessionUpdated","event_id":123}`},
		{"bad_TokenAuthorizeDecided", `{"event_type":"TokenAuthorizeDecided","event_id":123}`},
		{"bad_TokenAuthorizeRequested", `{"event_type":"TokenAuthorizeRequested","event_id":123}`},
	}

	for _, tc := range malformed {
		if _, err := ParseEvent([]byte(tc.payload)); err == nil {
			t.Fatalf("ParseEvent(%s) expected error for payload %s", tc.name, tc.payload)
		}
	}
}
