package gridmap_test

import (
	"testing"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
)

// --- NewMap ---

func TestNewMap_Valid(t *testing.T) {
	m, err := gridmap.NewMap(5, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil map")
	}
}

func TestNewMap_ZeroZero(t *testing.T) {
	m, err := gridmap.NewMap(0, 0)
	if err != nil {
		t.Fatalf("unexpected error for 1x1 grid (0,0): %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil map")
	}
}

func TestNewMap_MinimumValid(t *testing.T) {
	m, err := gridmap.NewMap(1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil map")
	}
}

func TestNewMap_MaximumValid(t *testing.T) {
	m, err := gridmap.NewMap(50, 50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m == nil {
		t.Fatal("expected non-nil map")
	}
}

func TestNewMap_ScentMapInitialized(t *testing.T) {
	m, err := gridmap.NewMap(5, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Scents == nil {
		t.Fatal("expected Scents map to be initialized")
	}
}

func TestNewMap_ZeroWidth(t *testing.T) {
	_, err := gridmap.NewMap(0, 5)
	if err != nil {
		t.Fatalf("unexpected error for zero width (valid 1-column grid): %v", err)
	}
}

func TestNewMap_ZeroHeight(t *testing.T) {
	_, err := gridmap.NewMap(5, 0)
	if err != nil {
		t.Fatalf("unexpected error for zero height (valid 1-row grid): %v", err)
	}
}

func TestNewMap_NegativeWidth(t *testing.T) {
	_, err := gridmap.NewMap(-1, 5)
	if err == nil {
		t.Fatal("expected error for negative width")
	}
}

func TestNewMap_NegativeHeight(t *testing.T) {
	_, err := gridmap.NewMap(5, -1)
	if err == nil {
		t.Fatal("expected error for negative height")
	}
}

func TestNewMap_WidthExceedsMax(t *testing.T) {
	_, err := gridmap.NewMap(51, 5)
	if err == nil {
		t.Fatal("expected error for width exceeding maximum")
	}
}

func TestNewMap_HeightExceedsMax(t *testing.T) {
	_, err := gridmap.NewMap(5, 51)
	if err == nil {
		t.Fatal("expected error for height exceeding maximum")
	}
}

// --- IsValidCoord ---

func TestIsValidCoord_Interior(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if !m.IsValidCoord(gridmap.Coord{X: 2, Y: 2}) {
		t.Error("expected (2,2) to be valid")
	}
}

func TestIsValidCoord_Origin(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if !m.IsValidCoord(gridmap.Coord{X: 0, Y: 0}) {
		t.Error("expected (0,0) to be valid")
	}
}

func TestIsValidCoord_UpperRightCorner(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if !m.IsValidCoord(gridmap.Coord{X: 5, Y: 5}) {
		t.Error("expected (5,5) to be valid on a 5x5 map")
	}
}

func TestIsValidCoord_MaxX(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if !m.IsValidCoord(gridmap.Coord{X: 5, Y: 0}) {
		t.Error("expected (5,0) to be valid")
	}
}

func TestIsValidCoord_MaxY(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if !m.IsValidCoord(gridmap.Coord{X: 0, Y: 5}) {
		t.Error("expected (0,5) to be valid")
	}
}

func TestIsValidCoord_XExceedsMax(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.IsValidCoord(gridmap.Coord{X: 6, Y: 0}) {
		t.Error("expected (6,0) to be invalid")
	}
}

func TestIsValidCoord_YExceedsMax(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.IsValidCoord(gridmap.Coord{X: 0, Y: 6}) {
		t.Error("expected (0,6) to be invalid")
	}
}

func TestIsValidCoord_NegativeX(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.IsValidCoord(gridmap.Coord{X: -1, Y: 0}) {
		t.Error("expected (-1,0) to be invalid")
	}
}

func TestIsValidCoord_NegativeY(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.IsValidCoord(gridmap.Coord{X: 0, Y: -1}) {
		t.Error("expected (0,-1) to be invalid")
	}
}

// --- DirectionFromString ---

func TestDirectionFromString_Valid(t *testing.T) {
	cases := []struct {
		input    string
		expected gridmap.Direction
	}{
		{"N", gridmap.North},
		{"E", gridmap.East},
		{"S", gridmap.South},
		{"W", gridmap.West},
	}
	for _, c := range cases {
		got := gridmap.DirectionFromString(c.input)
		if got != c.expected {
			t.Errorf("DirectionFromString(%q) = %v, want %v", c.input, got, c.expected)
		}
	}
}

func TestDirectionFromString_Lowercase(t *testing.T) {
	for _, s := range []string{"n", "e", "s", "w"} {
		if gridmap.DirectionFromString(s) != gridmap.Invalid {
			t.Errorf("expected Invalid for %q", s)
		}
	}
}

func TestDirectionFromString_Empty(t *testing.T) {
	if gridmap.DirectionFromString("") != gridmap.Invalid {
		t.Error("expected Invalid for empty string")
	}
}

func TestDirectionFromString_Unknown(t *testing.T) {
	if gridmap.DirectionFromString("X") != gridmap.Invalid {
		t.Error("expected Invalid for unknown string")
	}
}

// --- CoordFromString ---

func TestCoordFromString_Valid(t *testing.T) {
	cases := []struct {
		input string
		want  gridmap.Coord
	}{
		{"0,0", gridmap.Coord{X: 0, Y: 0}},
		{"1,2", gridmap.Coord{X: 1, Y: 2}},
		{"123123123,3534535", gridmap.Coord{X: 123123123, Y: 3534535}},
		{"-1,5", gridmap.Coord{X: -1, Y: 5}},
		{"0,50", gridmap.Coord{X: 0, Y: 50}},
	}
	for _, c := range cases {
		got, err := gridmap.CoordFromString(c.input)
		if err != nil {
			t.Errorf("CoordFromString(%q) unexpected error: %v", c.input, err)
			continue
		}
		if got != c.want {
			t.Errorf("CoordFromString(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}

func TestCoordFromString_Invalid(t *testing.T) {
	cases := []string{
		"",
		"1",
		"1,2,3",
		"abc,def",
		"1,abc",
		"abc,1",
		"1,2x",
		"1x,2",
		"01,2",
		" 1,2",
		"1, 2",
		",",
		"1,",
		",2",
	}
	for _, input := range cases {
		_, err := gridmap.CoordFromString(input)
		if err == nil {
			t.Errorf("CoordFromString(%q) expected error, got nil", input)
		}
	}
}

// --- Direction.RotateLeft ---

func TestRotateLeft(t *testing.T) {
	cases := []struct {
		input    gridmap.Direction
		expected gridmap.Direction
	}{
		{gridmap.North, gridmap.West},
		{gridmap.West, gridmap.South},
		{gridmap.South, gridmap.East},
		{gridmap.East, gridmap.North},
	}
	for _, c := range cases {
		got := c.input.RotateLeft()
		if got != c.expected {
			t.Errorf("RotateLeft(%v) = %v, want %v", c.input, got, c.expected)
		}
	}
}

func TestRotateLeft_FullCycle(t *testing.T) {
	d := gridmap.North
	for range 4 {
		d = d.RotateLeft()
	}
	if d != gridmap.North {
		t.Errorf("expected North after 4 left rotations, got %v", d)
	}
}

func TestRotateLeft_Invalid(t *testing.T) {
	if gridmap.Invalid.RotateLeft() != gridmap.Invalid {
		t.Error("expected Invalid.RotateLeft() to return Invalid")
	}
}

// --- Direction.RotateRight ---

func TestRotateRight(t *testing.T) {
	cases := []struct {
		input    gridmap.Direction
		expected gridmap.Direction
	}{
		{gridmap.North, gridmap.East},
		{gridmap.East, gridmap.South},
		{gridmap.South, gridmap.West},
		{gridmap.West, gridmap.North},
	}
	for _, c := range cases {
		got := c.input.RotateRight()
		if got != c.expected {
			t.Errorf("RotateRight(%v) = %v, want %v", c.input, got, c.expected)
		}
	}
}

func TestRotateRight_FullCycle(t *testing.T) {
	d := gridmap.North
	for range 4 {
		d = d.RotateRight()
	}
	if d != gridmap.North {
		t.Errorf("expected North after 4 right rotations, got %v", d)
	}
}

func TestRotateRight_Invalid(t *testing.T) {
	if gridmap.Invalid.RotateRight() != gridmap.Invalid {
		t.Error("expected Invalid.RotateRight() to return Invalid")
	}
}

// --- RecordScent ---

func TestRecordScent_Valid(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	err := m.RecordScent(gridmap.Coord{X: 3, Y: 3}, gridmap.North)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRecordScent_Idempotent(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	coord := gridmap.Coord{X: 3, Y: 3}
	if err := m.RecordScent(coord, gridmap.North); err != nil {
		t.Fatalf("first RecordScent failed: %v", err)
	}
	if err := m.RecordScent(coord, gridmap.North); err != nil {
		t.Fatalf("second RecordScent failed: %v", err)
	}
}

func TestRecordScent_MultipleDirectionsSameCoord(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	coord := gridmap.Coord{X: 3, Y: 3}
	if err := m.RecordScent(coord, gridmap.North); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := m.RecordScent(coord, gridmap.East); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !m.HasScent(coord, gridmap.North) {
		t.Error("expected North scent to be present")
	}
	if !m.HasScent(coord, gridmap.East) {
		t.Error("expected East scent to be present")
	}
}

func TestRecordScent_InvalidCoord(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	err := m.RecordScent(gridmap.Coord{X: 6, Y: 6}, gridmap.North)
	if err == nil {
		t.Fatal("expected error for out-of-bounds coordinate")
	}
}

func TestRecordScent_InvalidDirection(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	err := m.RecordScent(gridmap.Coord{X: 3, Y: 3}, gridmap.Invalid)
	if err == nil {
		t.Fatal("expected error for invalid direction")
	}
}

// --- HasScent ---

func TestHasScent_ExistsAfterRecord(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	coord := gridmap.Coord{X: 3, Y: 3}
	_ = m.RecordScent(coord, gridmap.North)
	if !m.HasScent(coord, gridmap.North) {
		t.Error("expected scent to be present")
	}
}

func TestHasScent_WrongDirection(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	coord := gridmap.Coord{X: 3, Y: 3}
	_ = m.RecordScent(coord, gridmap.North)
	if m.HasScent(coord, gridmap.East) {
		t.Error("expected no East scent when only North was recorded")
	}
}

func TestHasScent_NoScent(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.HasScent(gridmap.Coord{X: 3, Y: 3}, gridmap.North) {
		t.Error("expected no scent on fresh map")
	}
}

func TestHasScent_InvalidCoord(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.HasScent(gridmap.Coord{X: 6, Y: 6}, gridmap.North) {
		t.Error("expected false for out-of-bounds coordinate")
	}
}

func TestHasScent_InvalidDirection(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	if m.HasScent(gridmap.Coord{X: 3, Y: 3}, gridmap.Invalid) {
		t.Error("expected false for invalid direction")
	}
}

// --- Integration: boundary scent ---

func TestBoundaryScent(t *testing.T) {
	m, _ := gridmap.NewMap(5, 5)
	corner := gridmap.Coord{X: 5, Y: 5}
	if err := m.RecordScent(corner, gridmap.North); err != nil {
		t.Fatalf("failed to record scent at boundary: %v", err)
	}
	if !m.HasScent(corner, gridmap.North) {
		t.Error("expected scent at boundary corner (5,5)")
	}
}
