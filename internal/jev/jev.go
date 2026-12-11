// Package jev defines an internal contract, not a vendor wire format.
package jev

import (
	"context"
	"sentinel.local/sentinel/internal/contracts"
)

type Classifier interface {
	Classify(context.Context, contracts.Context) (contracts.Judgment, error)
}
type Mock struct{}

func (Mock) Classify(ctx context.Context, c contracts.Context) (contracts.Judgment, error) {
	if err := ctx.Err(); err != nil {
		return contracts.Judgment{}, err
	}
	if err := c.Validate(); err != nil {
		return contracts.Judgment{}, err
	}
	j := contracts.Judgment{Category: "unknown", Workflow: "manual_triage", ModelVersion: "mock-rules-v1", InputHash: c.Hash()}
	switch c.Signal {
	case "OOMKilled":
		j.Category = "memory_pressure"
		j.Workflow = "investigate_oom"
	case "CrashLoopBackOff":
		j.Category = "startup"
		j.Workflow = "investigate_startup"
	case "ImagePullBackOff":
		j.Category = "image_pull"
		j.Workflow = "investigate_image_pull"
	}
	// Mock confidence stays zero: rule matching is not calibrated vendor certainty.
	return j, nil
}

// SafeClassify abstains on errors, malformed answers and uncertainty.
// Implementations must honor context cancellation; no live implementation is wired.
func SafeClassify(ctx context.Context, a Classifier, c contracts.Context) (contracts.Judgment, error) {
	if err := c.Validate(); err != nil {
		return contracts.Judgment{}, err
	}
	fallback := contracts.Judgment{Category: "unknown", Workflow: "manual_triage", ModelVersion: "fallback-v1", InputHash: c.Hash()}
	j, err := a.Classify(ctx, c)
	if err != nil || ctx.Err() != nil || j.Validate(c) != nil || j.Confidence < 0.8 {
		return fallback, nil
	}
	return j, nil
}
