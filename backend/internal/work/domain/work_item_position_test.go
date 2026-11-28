package domain

import (
	"errors"
	"math"
	"testing"
)

func TestValidateWorkItemPositionAndParsePlacementRef(t *testing.T) {
	if err := ValidateWorkItemPosition(0); err != nil {
		t.Fatalf("ValidateWorkItemPosition(0) = %v", err)
	}
	if err := ValidateWorkItemPosition(1024.5); err != nil {
		t.Fatalf("ValidateWorkItemPosition(1024.5) = %v", err)
	}
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := ValidateWorkItemPosition(bad); !errors.Is(err, ErrInvalidWorkItemPosition) {
			t.Errorf("ValidateWorkItemPosition(%v) = %v; want ErrInvalidWorkItemPosition", bad, err)
		}
	}
	id, err := ParsePlacementRef("66666666-6666-6666-6666-666666666661")
	if err != nil || id != "66666666-6666-6666-6666-666666666661" {
		t.Fatalf("ParsePlacementRef valid = %q, %v", id, err)
	}
	if _, err := ParsePlacementRef("not-a-uuid"); !errors.Is(err, ErrInvalidPlacement) {
		t.Errorf("ParsePlacementRef invalid = %v; want ErrInvalidPlacement", err)
	}
}

func TestNextColumnPosition(t *testing.T) {
	if got := NextColumnPosition(nil); got != WorkItemPositionStep {
		t.Fatalf("empty NextColumnPosition = %v; want %v", got, WorkItemPositionStep)
	}
	ordered := []PositionedWorkItem{
		{ID: "a", Position: 1024},
		{ID: "b", Position: 3072},
		{ID: "c", Position: 2048},
	}
	if got := NextColumnPosition(ordered); got != 4096 {
		t.Fatalf("NextColumnPosition = %v; want 4096", got)
	}
}

func TestComputePlacementPosition(t *testing.T) {
	idA, idB, idC, idNew := WorkItemID("a"), WorkItemID("b"), WorkItemID("c"), WorkItemID("new")
	ordered := []PositionedWorkItem{
		{ID: idA, Position: 1024},
		{ID: idB, Position: 2048},
		{ID: idC, Position: 3072},
	}
	cases := []struct {
		name    string
		moving  WorkItemID
		before  *WorkItemID
		after   *WorkItemID
		wantPos float64
	}{
		{"before first", idNew, &idA, nil, 512},
		{"before middle", idNew, &idB, nil, 1536},
		{"after last", idNew, nil, &idC, 4096},
		{"after first", idNew, nil, &idA, 1536},
		{"between A and B", idC, &idB, &idA, 1536},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pos, rebal, err := ComputePlacementPosition(ordered, tc.moving, tc.before, tc.after)
			if err != nil || pos != tc.wantPos || rebal != nil {
				t.Fatalf("got pos=%v rebal=%v err=%v; want %v", pos, rebal, err, tc.wantPos)
			}
		})
	}
}

func TestComputePlacementPositionRebalance(t *testing.T) {
	idA, idB, idC := WorkItemID("a"), WorkItemID("b"), WorkItemID("c")
	tight := []PositionedWorkItem{
		{ID: idA, Position: 1.0},
		{ID: idB, Position: 1.0 + 1e-7},
	}
	pos, rebal, err := ComputePlacementPosition(tight, idC, &idB, &idA)
	if err != nil || pos != 2048 {
		t.Fatalf("rebalance = %v, %v, %v", pos, rebal, err)
	}
	if rebal[idA] != 1024 || rebal[idC] != 2048 || rebal[idB] != 3072 {
		t.Fatalf("rebalanced map = %+v", rebal)
	}
}

func TestComputePlacementPositionErrors(t *testing.T) {
	idA, idB, idC, missing := WorkItemID("a"), WorkItemID("b"), WorkItemID("c"), WorkItemID("missing")
	ordered := []PositionedWorkItem{{ID: idA, Position: 1024}, {ID: idB, Position: 2048}}
	cases := []struct {
		name   string
		moving WorkItemID
		before *WorkItemID
		after  *WorkItemID
	}{
		{"self before", idA, &idA, nil},
		{"self after", idA, nil, &idA},
		{"missing before", idC, &missing, nil},
		{"missing after", idC, nil, &missing},
		{"inverted", idC, &idA, &idB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := ComputePlacementPosition(ordered, tc.moving, tc.before, tc.after); !errors.Is(err, ErrInvalidPlacement) {
				t.Errorf("err = %v; want ErrInvalidPlacement", err)
			}
		})
	}
}
