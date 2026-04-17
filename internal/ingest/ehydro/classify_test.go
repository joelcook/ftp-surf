package ehydro

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func mkRec(days int, id string) SurveyRecord {
	base := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	t := base.AddDate(0, 0, -days)
	return SurveyRecord{JobID: id, DateStart: t, DateEnd: t, SurveyType: "CS", FeatureName: "FORT PIERCE HARBOR", District: "CESAJ"}
}

var now = time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)

func TestClassify_EmptyReturnsUnknown(t *testing.T) {
	c := Classify(nil, now)
	if c.State != StateUnknown {
		t.Fatalf("got %q", c.State)
	}
	if c.ObservedAt != (time.Time{}) {
		t.Error("ObservedAt should be zero for unknown")
	}
}

func TestClassify_SingleSurveyFallsBackToNormal(t *testing.T) {
	// Single isolated survey — no cluster, so we don't know dredging state.
	recs := []SurveyRecord{mkRec(30, "a")}
	c := Classify(recs, now)
	if c.State != StateNormal {
		t.Fatalf("single survey → expected normal, got %q", c.State)
	}
	if !strings.Contains(c.Reason, "no dredging clusters") {
		t.Errorf("reason should call out missing clusters: %s", c.Reason)
	}
}

func TestClassify_RecentClusterPostBypass(t *testing.T) {
	// Cluster 60 days ago (well within PostBypassWindow of 20 weeks = 140 days).
	recs := []SurveyRecord{
		mkRec(60, "a"), mkRec(61, "b"), mkRec(62, "c"),
		mkRec(200, "old"),
	}
	c := Classify(recs, now)
	if c.State != StatePostBypass {
		t.Fatalf("recent cluster → expected post-bypass, got %q", c.State)
	}
	if c.ObservedAt.IsZero() {
		t.Error("ObservedAt must be populated")
	}
	var ev map[string]any
	if err := json.Unmarshal([]byte(c.Evidence), &ev); err != nil {
		t.Fatal(err)
	}
	if ev["cluster_size"].(float64) < 3 {
		t.Errorf("cluster_size should reflect the 3-survey cluster: %v", ev)
	}
}

func TestClassify_MediumAgeNormal(t *testing.T) {
	// Cluster 300 days ago (>20 wk but <18 mo).
	recs := []SurveyRecord{
		mkRec(300, "a"), mkRec(302, "b"),
	}
	c := Classify(recs, now)
	if c.State != StateNormal {
		t.Fatalf("mid-cycle → expected normal, got %q (reason: %s)", c.State, c.Reason)
	}
}

func TestClassify_VeryOldClusterPreDredge(t *testing.T) {
	// Cluster 3 years ago — no dredging in too long.
	recs := []SurveyRecord{
		mkRec(3*365, "a"), mkRec(3*365+1, "b"),
	}
	c := Classify(recs, now)
	if c.State != StatePreDredge {
		t.Fatalf("old-only cluster → expected pre-dredge, got %q", c.State)
	}
}

func TestClassify_IgnoresSingletonsAfterCluster(t *testing.T) {
	// A more recent singleton monitoring survey should NOT override an older cluster.
	recs := []SurveyRecord{
		mkRec(60, "cluster-a"), mkRec(61, "cluster-b"),
		mkRec(10, "recent-singleton"), // 10 days ago, alone
	}
	c := Classify(recs, now)
	if c.State != StatePostBypass {
		t.Fatalf("expected post-bypass from older cluster, got %q (reason: %s)", c.State, c.Reason)
	}
	// Cluster end should be -60d, NOT -10d.
	expect := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC).Add(-24 * time.Hour) // -61 days
	if c.ObservedAt.Before(expect) || c.ObservedAt.After(expect.AddDate(0, 0, 3)) {
		// Give it a 3-day window since the cluster spans 60-61 days back.
		t.Errorf("ObservedAt should be at cluster end (~-60d): got %v, expected near %v", c.ObservedAt, expect)
	}
}

func TestClassify_FortPierceFixtureAsOfApril2026(t *testing.T) {
	// End-to-end: parse the real Fort Pierce fixture, classify as of today.
	// Real data has a cluster on 2025-04-08..10 (4 surveys), which is ~1 year
	// before our test `now`. Expected: normal (between post-bypass window and
	// pre-dredge overdue).
	f, err := os.Open("testdata/fort_pierce.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	c := Classify(recs, now)
	if c.State != StateNormal {
		t.Errorf("expected normal 1 yr after April 2025 cluster, got %q (reason: %s)", c.State, c.Reason)
	}
}
