// This Phase 0 entrypoint is an offline capability demo, not an informer.
package main

import (
	"context"
	"encoding/json"
	"os"
	"sentinel.local/sentinel/internal/contracts"
	"sentinel.local/sentinel/internal/gateway"
	"sentinel.local/sentinel/internal/jev"
	"sentinel.local/sentinel/internal/mcp"
)

func main() {
	ctx := context.Background()
	out := json.NewEncoder(os.Stdout)
	for _, signal := range []string{"OOMKilled", "CrashLoopBackOff", "ImagePullBackOff"} {
		c := contracts.Context{SchemaVersion: "v1", Signal: signal}
		j, err := (jev.Mock{}).Classify(ctx, c)
		if err != nil {
			panic(err)
		}
		if err = j.Validate(c); err != nil {
			panic(err)
		}
		if err = out.Encode(map[string]any{"adapter": "mock", "context": c, "judgment": j}); err != nil {
			panic(err)
		}
	}
	e, err := (mcp.Mock{}).Read(ctx, mcp.Request{Tool: "get_pod", Cluster: "synthetic", Namespace: "sentinel-demo", Name: "demo-pod", UID: "synthetic-uid"})
	if err != nil {
		panic(err)
	}
	if err = out.Encode(map[string]any{"adapter": "fixture-not-live-mcp", "evidence": e, "mutation": gateway.EvaluateMutation()}); err != nil {
		panic(err)
	}
}
