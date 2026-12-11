// Package gateway intentionally contains no executor or Kubernetes client.
package gateway

type Decision struct {
	Allow  bool   `json:"allow"`
	Reason string `json:"reason"`
}

func EvaluateMutation() Decision { return Decision{Allow: false, Reason: "MVP_MUTATIONS_DISABLED"} }
