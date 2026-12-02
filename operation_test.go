package polygol

import "testing"

func TestOperationReturnsInvalidClipGeomError(t *testing.T) {
	validSquare := Geom{
		{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}},
	}
	// A point with missing coordinates fails validation in newMultiPolyIn.
	invalidClip := Geom{
		{{{0}}},
	}

	_, errSubj := Intersection(invalidClip, validSquare)
	if errSubj == nil {
		t.Fatal("expected error for invalid subject geometry")
	}

	resClip, errClip := Intersection(validSquare, invalidClip)
	if errClip == nil {
		t.Fatalf("expected error for invalid clip geometry, got nil error and result %v", resClip)
	}
}

func TestIntersectionDisjointBboxEarlyExit(t *testing.T) {
	sqA := Geom{
		{{{0, 0}, {2, 0}, {2, 2}, {0, 2}, {0, 0}}},
	}
	sqB := Geom{
		{{{10, 10}, {12, 10}, {12, 12}, {10, 12}, {10, 10}}},
	}

	got, err := Intersection(sqA, sqB)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty intersection for disjoint polygons, got %v", got)
	}
}
