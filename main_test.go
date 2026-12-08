package main

import (
	"bytes"
	"math"
	"testing"
)

func TestBuildQuery(t *testing.T) {
	got := buildQuery(0xABCD, "github.com")
	want := []byte{0xAB, 0xCD, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0,
		6, 'g', 'i', 't', 'h', 'u', 'b', 3, 'c', 'o', 'm', 0, 0, 1, 0, 1}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
}

func TestComputeStats(t *testing.T) {
	r := computeStats(server{}, []float64{10, 30, 20, 40}, 5)
	if r.Avg != 25 || r.Med != 25 || r.Jitter != 30 || r.Rel != 80 || !r.OK {
		t.Fatalf("bad stats: %+v", r)
	}
	if r := computeStats(server{}, []float64{5, 1, 9}, 3); r.Med != 5 {
		t.Fatalf("odd median: got %v", r.Med)
	}
	if r := computeStats(server{}, nil, 50); r.OK || r.Score != 0 {
		t.Fatalf("unreachable should score 0: %+v", r)
	}
}

func TestScoreAndGrade(t *testing.T) {
	if s := compositeScore(0, 0, 0, 100); s != 100 {
		t.Fatalf("perfect score: got %v", s)
	}
	if s := compositeScore(600, 600, 300, 0); s != 0 {
		t.Fatalf("capped score: got %v", s)
	}
	// 0.4*90 + 0.25*90 + 0.25*80 + 0.1*100 = 88.5
	if s := compositeScore(50, 50, 40, 100); math.Abs(s-88.5) > 1e-9 {
		t.Fatalf("got %v", s)
	}
	for score, want := range map[float64]string{95: "A+", 94.6: "A+", 90: "A", 84.4: "B+", 50: "D", 49.4: "F"} {
		if g := letterGrade(score); g != want {
			t.Errorf("letterGrade(%v) = %s, want %s", score, g, want)
		}
	}
}
