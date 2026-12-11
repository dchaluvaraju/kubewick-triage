package gateway

import "testing"

func TestMVPAlwaysDenies(t *testing.T) {
	d := EvaluateMutation()
	if d.Allow || d.Reason != "MVP_MUTATIONS_DISABLED" {
		t.Fatal(d)
	}
}
