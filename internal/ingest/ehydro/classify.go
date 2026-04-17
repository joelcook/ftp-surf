package ehydro

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// Inferred bar-state values. These mirror scoring.BarKind string values so
// callers can round-trip through the bar_state_obs table without translation.
const (
	StateUnknown     = "unknown"
	StateNormal      = "normal"
	StatePostBypass  = "post-bypass"
	StatePreDredge   = "pre-dredge"
)

// Classification is the structured output of Classify: the inferred state with
// a natural-language reason and a JSON evidence blob suitable for persisting
// in bar_state_obs.evidence.
type Classification struct {
	State      string
	Reason     string
	ObservedAt time.Time
	Evidence   string // JSON
}

// Tunables. These are specific to how USACE Jacksonville documents Fort Pierce
// Harbor: only 'CS' (Condition Survey), 'XC', and 'OT' codes appear — no
// AD/BD/DS. Dredging *events* show up instead as CLUSTERS of surveys within a
// few days (e.g. 2025-04-08, 2025-04-09, 2025-04-10 bracketing the April 2025
// dredge). Between clusters, routine monitoring is single surveys months
// apart. So the classifier detects clusters, not codes.
const (
	ClusterWindow    = 14 * 24 * time.Hour // surveys within this span = same cluster
	ClusterMinSize   = 2                   // ≥N surveys in the window = dredging bracket
	PostBypassWindow = 20 * 7 * 24 * time.Hour  // 20 weeks post-cluster → post-bypass
	PreDredgeAfter   = 18 * 30 * 24 * time.Hour // >18 months → overdue
)

// Classify infers bar state from the full SurveyRecord history. It returns
// StateUnknown only when the list is empty. All other outcomes include a
// populated ObservedAt and a JSON evidence payload.
//
// Logic:
//   - Group surveys by date_end into clusters using ClusterWindow.
//   - The most recent cluster with size ≥ ClusterMinSize is treated as the
//     last dredging event (its end-date is "T+0" for the sand cycle).
//   - If no such cluster exists, fall back to the most recent survey's date
//     as a coarse "normal" reference.
func Classify(surveys []SurveyRecord, now time.Time) Classification {
	if len(surveys) == 0 {
		return Classification{State: StateUnknown, Reason: "no eHydro surveys on record", Evidence: `{"count":0}`}
	}
	sorted := make([]SurveyRecord, len(surveys))
	copy(sorted, surveys)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].DateEnd.Before(sorted[j].DateEnd) })

	clusters := groupClusters(sorted, ClusterWindow)
	lastCluster := mostRecentClusterAtLeast(clusters, ClusterMinSize)

	// Fallback: no multi-survey clusters yet. Use the latest single survey as a
	// weak signal for "normal" — we know there's monitoring, we just don't
	// know when the last dredge occurred.
	if lastCluster == nil {
		latest := sorted[len(sorted)-1]
		ev, _ := json.Marshal(map[string]any{
			"clusters":        0,
			"latest_job_id":   latest.JobID,
			"latest_date_end": latest.DateEnd.Unix(),
		})
		return Classification{
			State:      StateNormal,
			Reason:     "no dredging clusters detected in survey history",
			ObservedAt: latest.DateEnd,
			Evidence:   string(ev),
		}
	}

	clusterEnd := lastCluster[len(lastCluster)-1].DateEnd
	age := now.Sub(clusterEnd)
	jobIDs := make([]string, len(lastCluster))
	for i, r := range lastCluster {
		jobIDs[i] = r.JobID
	}
	ev, _ := json.Marshal(map[string]any{
		"cluster_size":       len(lastCluster),
		"cluster_start":      lastCluster[0].DateEnd.Unix(),
		"cluster_end":        clusterEnd.Unix(),
		"cluster_job_ids":    jobIDs,
		"age_days":           int(age.Hours() / 24),
	})

	switch {
	case age < 0:
		// Cluster is in the future (shouldn't happen but be defensive).
		return Classification{
			State:      StateNormal,
			Reason:     "cluster end date is in the future — ignoring",
			ObservedAt: clusterEnd,
			Evidence:   string(ev),
		}
	case age <= PostBypassWindow:
		weeks := int(age.Hours() / (24 * 7))
		return Classification{
			State:      StatePostBypass,
			Reason:     fmt.Sprintf("%d wk since last survey cluster — sand recovery window (post-dredge bars rebuilding)", weeks),
			ObservedAt: clusterEnd,
			Evidence:   string(ev),
		}
	case age <= PreDredgeAfter:
		months := int(age.Hours() / (24 * 30))
		return Classification{
			State:      StateNormal,
			Reason:     fmt.Sprintf("%d mo since last survey cluster — stable cycle", months),
			ObservedAt: clusterEnd,
			Evidence:   string(ev),
		}
	default:
		months := int(age.Hours() / (24 * 30))
		return Classification{
			State:      StatePreDredge,
			Reason:     fmt.Sprintf("%d mo since last survey cluster — dredging overdue, bars likely worn", months),
			ObservedAt: clusterEnd,
			Evidence:   string(ev),
		}
	}
}

// groupClusters partitions surveys (sorted ascending by DateEnd) into
// contiguous groups where consecutive surveys are within `window` of each
// other.
func groupClusters(sorted []SurveyRecord, window time.Duration) [][]SurveyRecord {
	if len(sorted) == 0 {
		return nil
	}
	var out [][]SurveyRecord
	cur := []SurveyRecord{sorted[0]}
	for i := 1; i < len(sorted); i++ {
		if sorted[i].DateEnd.Sub(cur[len(cur)-1].DateEnd) <= window {
			cur = append(cur, sorted[i])
		} else {
			out = append(out, cur)
			cur = []SurveyRecord{sorted[i]}
		}
	}
	out = append(out, cur)
	return out
}

func mostRecentClusterAtLeast(clusters [][]SurveyRecord, minSize int) []SurveyRecord {
	for i := len(clusters) - 1; i >= 0; i-- {
		if len(clusters[i]) >= minSize {
			return clusters[i]
		}
	}
	return nil
}
