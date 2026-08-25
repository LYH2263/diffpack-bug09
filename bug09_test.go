package diffpack_test

import (
	"context"
	"testing"

	dp "github.com/LYH2263/go-diffpack"
)

func TestBug09_MarkVerifiedStatus(t *testing.T) {
	p := newPacker(t)
	_, _ = p.BuildDelta(context.Background(), "m1", []byte("a"), []byte("b"))
	if err := p.MarkVerified("m1"); err != nil {
		t.Fatal(err)
	}
	j, err := p.GetJob("m1")
	if err != nil {
		t.Fatal(err)
	}
	if j.Status != dp.JobVerified {
		t.Fatalf("status=%s want verified", j.Status)
	}
}
