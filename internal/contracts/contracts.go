package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
)

// Context contains only synthetic or approved minimized facts, never raw logs.
type Context struct {
	SchemaVersion string `json:"schema_version"`
	Signal        string `json:"signal"`
}

func (c Context) Validate() error {
	if c.SchemaVersion != "v1" {
		return errors.New("unsupported context version")
	}
	switch c.Signal {
	case "OOMKilled", "CrashLoopBackOff", "ImagePullBackOff", "unknown":
		return nil
	}
	return errors.New("signal is not allowlisted")
}
func (c Context) Hash() string {
	b, _ := json.Marshal(c)
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:])
}

type Judgment struct {
	Category     string  `json:"category"`
	Workflow     string  `json:"workflow"`
	Confidence   float64 `json:"confidence"`
	ModelVersion string  `json:"model_version"`
	InputHash    string  `json:"input_hash"`
}

func (j Judgment) Validate(c Context) error {
	pairs := map[string]string{"memory_pressure": "investigate_oom", "startup": "investigate_startup", "image_pull": "investigate_image_pull", "unknown": "manual_triage"}
	w, ok := pairs[j.Category]
	if !ok || w != j.Workflow || j.ModelVersion == "" || j.InputHash != c.Hash() || math.IsNaN(j.Confidence) || math.IsInf(j.Confidence, 0) || j.Confidence < 0 || j.Confidence > 1 {
		return errors.New("invalid judgment")
	}
	return nil
}
