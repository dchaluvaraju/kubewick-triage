package mcp

import (
	"context"
	"testing"
)

func TestScopeAndToolBoundary(t *testing.T) {
	good := Request{Tool: "get_pod", Cluster: "synthetic", Namespace: "sentinel-demo", Name: "demo-pod", UID: "synthetic-uid"}
	e, err := (Mock{}).Read(context.Background(), good)
	if err != nil || !e.Synthetic || e.UID != good.UID {
		t.Fatal(e, err)
	}
	for _, change := range []func(*Request){func(r *Request) { r.Tool = "delete_pod" }, func(r *Request) { r.Namespace = "kube-system" }, func(r *Request) { r.Cluster = "production" }, func(r *Request) { r.UID = "recreated" }, func(r *Request) { r.Name = "other" }} {
		r := good
		change(&r)
		if _, err := (Mock{}).Read(context.Background(), r); err == nil {
			t.Fatal("accepted forbidden request")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (Mock{}).Read(ctx, good); err == nil {
		t.Fatal("ignored cancellation")
	}
}
