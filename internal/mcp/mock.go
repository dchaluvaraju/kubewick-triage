// Package mcp provides a fixture adapter only; it is not an MCP transport.
package mcp

import (
	"context"
	"errors"
)

type Request struct{ Tool, Cluster, Namespace, Name, UID string }
type Evidence struct {
	Source          string `json:"source"`
	UID             string `json:"uid"`
	ResourceVersion string `json:"resource_version"`
	Synthetic       bool   `json:"synthetic"`
}
type Reader interface {
	Read(context.Context, Request) (Evidence, error)
}
type Mock struct{}

func (Mock) Read(ctx context.Context, r Request) (Evidence, error) {
	if err := ctx.Err(); err != nil {
		return Evidence{}, err
	}
	if r.Tool != "get_pod" || r.Cluster != "synthetic" || r.Namespace != "sentinel-demo" || r.Name != "demo-pod" || r.UID != "synthetic-uid" {
		return Evidence{}, errors.New("scope or tool denied")
	}
	return Evidence{Source: "fixture:demo-pod", UID: r.UID, ResourceVersion: "1", Synthetic: true}, nil
}
