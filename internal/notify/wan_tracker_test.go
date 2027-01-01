package notify

import (
	"strings"
	"testing"
	"time"
)

func TestWANStateTrackerUpsertTransitions(t *testing.T) {
	tr := NewWANStateTracker()
	t0 := time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC)

	// 1. Initial UP baseline -> silent
	evs := tr.Observe(t0, []WANObservation{{WANName: "wan1", Interface: "ppp0", Family: 4, State: "HEALTHY"}})
	if len(evs) != 0 {
		t.Fatalf("expected no event on initial UP baseline, got %+v", evs)
	}

	// 2. UP -> DOWN -> emits upsert fail event
	t1 := t0.Add(30 * time.Second)
	evs = tr.Observe(t1, []WANObservation{{WANName: "wan1", Interface: "ppp0", Family: 4, State: "UNHEALTHY", Detail: "probe timeout"}})
	if len(evs) != 1 || evs[0].Status != "fail" || evs[0].Mode != "upsert" || evs[0].LogicalMessageKey != "nexvia:link:wan1:v4" {
		t.Fatalf("unexpected DOWN event: %+v", evs)
	}

	// 3. Repeated DOWN -> no duplicate spam
	evs = tr.Observe(t1.Add(10*time.Second), []WANObservation{{WANName: "wan1", Interface: "ppp0", Family: 4, State: "UNHEALTHY"}})
	if len(evs) != 0 {
		t.Fatalf("expected no duplicate DOWN event, got %+v", evs)
	}

	// 4. DOWN -> UP -> emits upsert ok event with same logicalMessageKey & duration
	t2 := t1.Add(2*time.Minute + 18*time.Second)
	evs = tr.Observe(t2, []WANObservation{{WANName: "wan1", Interface: "ppp0", Family: 4, State: "HEALTHY"}})
	if len(evs) != 1 || evs[0].Status != "ok" || evs[0].Mode != "upsert" || evs[0].LogicalMessageKey != "nexvia:link:wan1:v4" {
		t.Fatalf("unexpected UP recovery event: %+v", evs)
	}
	if !strings.Contains(evs[0].Detail, "2 分 18 秒") {
		t.Fatalf("expected downtime duration in detail, got %q", evs[0].Detail)
	}
}
