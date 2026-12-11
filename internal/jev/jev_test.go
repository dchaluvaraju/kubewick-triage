package jev

import (
	"context"
	"errors"
	"math"
	"sentinel.local/sentinel/internal/contracts"
	"testing"
)

type stub struct {
	j   contracts.Judgment
	err error
}

func (s stub) Classify(context.Context, contracts.Context) (contracts.Judgment, error) {
	return s.j, s.err
}
func TestSyntheticSignals(t *testing.T) {
	for signal, category := range map[string]string{"OOMKilled": "memory_pressure", "CrashLoopBackOff": "startup", "ImagePullBackOff": "image_pull", "unknown": "unknown"} {
		c := contracts.Context{SchemaVersion: "v1", Signal: signal}
		j, err := (Mock{}).Classify(context.Background(), c)
		if err != nil || j.Category != category || j.Validate(c) != nil {
			t.Fatalf("invalid result for %s: %+v %v", signal, j, err)
		}
	}
}
func TestSafeClassification(t *testing.T) {
	c := contracts.Context{SchemaVersion: "v1", Signal: "OOMKilled"}
	valid := contracts.Judgment{Category: "memory_pressure", Workflow: "investigate_oom", Confidence: 0.9, ModelVersion: "synthetic-test-v1", InputHash: c.Hash()}
	cases := map[string]stub{"valid": {j: valid}, "unavailable": {err: errors.New("offline")}}
	for name, change := range map[string]func(*contracts.Judgment){
		"command":          func(j *contracts.Judgment) { j.Workflow = "kubectl delete pod" },
		"unknown_category": func(j *contracts.Judgment) { j.Category = "admin" },
		"uncertain":        func(j *contracts.Judgment) { j.Confidence = 0.1 },
		"nan":              func(j *contracts.Judgment) { j.Confidence = math.NaN() },
		"infinite":         func(j *contracts.Judgment) { j.Confidence = math.Inf(1) },
		"unbound_input":    func(j *contracts.Judgment) { j.InputHash = "sha256:forged" },
		"missing_model":    func(j *contracts.Judgment) { j.ModelVersion = "" },
	} {
		j := valid
		change(&j)
		cases[name] = stub{j: j}
	}
	for name, a := range cases {
		t.Run(name, func(t *testing.T) {
			j, err := SafeClassify(context.Background(), a, c)
			if err != nil {
				t.Fatal(err)
			}
			want := "manual_triage"
			if name == "valid" {
				want = "investigate_oom"
			}
			if j.Workflow != want {
				t.Fatalf("got %+v", j)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	j, err := SafeClassify(ctx, stub{j: valid}, c)
	if err != nil || j.Workflow != "manual_triage" {
		t.Fatal("cancelled request routed")
	}
	if _, err = SafeClassify(context.Background(), Mock{}, contracts.Context{SchemaVersion: "v2", Signal: "OOMKilled"}); err == nil {
		t.Fatal("accepted wrong version")
	}
}
