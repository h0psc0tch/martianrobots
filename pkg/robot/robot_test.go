package robot_test

import (
	"errors"
	"testing"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
	"github.com/h0psc0tch/martianrobots/pkg/robot"
)

// helpers

func newMap(t *testing.T, w, h int) *gridmap.Map {
	t.Helper()
	m, err := gridmap.NewMap(w, h)
	if err != nil {
		t.Fatalf("newMap(%d,%d): %v", w, h, err)
	}
	return m
}

func newRobot(t *testing.T, m *gridmap.Map, x, y int, dir gridmap.Direction) *robot.Robot {
	t.Helper()
	r, err := robot.NewRobot(m, gridmap.Coord{X: x, Y: y}, dir)
	if err != nil {
		t.Fatalf("NewRobot: %v", err)
	}
	return r
}

// ── NewRobot ──────────────────────────────────────────────────────────────────

func TestNewRobot_HappyPath(t *testing.T) {
	m := newMap(t, 5, 5)
	dirs := []gridmap.Direction{gridmap.North, gridmap.East, gridmap.South, gridmap.West}
	for _, d := range dirs {
		r, err := robot.NewRobot(m, gridmap.Coord{X: 2, Y: 2}, d)
		if err != nil {
			t.Errorf("direction %v: unexpected error: %v", d, err)
		}
		if r == nil {
			t.Errorf("direction %v: expected non-nil robot", d)
		}
	}
}

func TestNewRobot_CornerPositions(t *testing.T) {
	m := newMap(t, 5, 5)
	corners := []gridmap.Coord{
		{X: 0, Y: 0},
		{X: 5, Y: 0},
		{X: 0, Y: 5},
		{X: 5, Y: 5},
	}
	for _, c := range corners {
		r, err := robot.NewRobot(m, c, gridmap.North)
		if err != nil {
			t.Errorf("corner %v: unexpected error: %v", c, err)
		}
		if r == nil {
			t.Errorf("corner %v: expected non-nil robot", c)
		}
	}
}

func TestNewRobot_NilMap(t *testing.T) {
	_, err := robot.NewRobot(nil, gridmap.Coord{X: 0, Y: 0}, gridmap.North)
	if err == nil {
		t.Fatal("expected error for nil map, got nil")
	}
}

func TestNewRobot_InvalidPosition(t *testing.T) {
	m := newMap(t, 5, 5)
	cases := []gridmap.Coord{
		{X: -1, Y: 0},
		{X: 0, Y: -1},
		{X: 6, Y: 0},
		{X: 0, Y: 6},
	}
	for _, c := range cases {
		_, err := robot.NewRobot(m, c, gridmap.North)
		if err == nil {
			t.Errorf("position %v: expected error, got nil", c)
		}
	}
}

func TestNewRobot_InvalidDirection(t *testing.T) {
	m := newMap(t, 5, 5)
	_, err := robot.NewRobot(m, gridmap.Coord{X: 0, Y: 0}, gridmap.Invalid)
	if err == nil {
		t.Fatal("expected error for invalid direction, got nil")
	}
}

// ── Forward ───────────────────────────────────────────────────────────────────

func TestForward_MovesNorth(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.North)
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := gridmap.Coord{X: 2, Y: 3}
	if r.Position != want {
		t.Errorf("got %v, want %v", r.Position, want)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after a valid move")
	}
}

func TestForward_MovesEast(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.East)
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := gridmap.Coord{X: 3, Y: 2}
	if r.Position != want {
		t.Errorf("got %v, want %v", r.Position, want)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after a valid move")
	}
}

func TestForward_MovesSouth(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.South)
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := gridmap.Coord{X: 2, Y: 1}
	if r.Position != want {
		t.Errorf("got %v, want %v", r.Position, want)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after a valid move")
	}
}

func TestForward_MovesWest(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.West)
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := gridmap.Coord{X: 1, Y: 2}
	if r.Position != want {
		t.Errorf("got %v, want %v", r.Position, want)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after a valid move")
	}
}

func TestForward_OutOfBounds_NorthEdge(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 5, gridmap.North)
	err := r.Forward()
	if !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("got %v, want ErrOutOfBounds", err)
	}
	if r.Position != (gridmap.Coord{X: 2, Y: 5}) {
		t.Errorf("position should not change on out-of-bounds: got %v", r.Position)
	}
	if !m.HasScent(gridmap.Coord{X: 2, Y: 5}) {
		t.Error("scent not recorded at north edge")
	}
	if !r.IsLost() {
		t.Error("expected IsLost() == true after moving out of bounds")
	}
}

func TestForward_OutOfBounds_EastEdge(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 5, 2, gridmap.East)
	err := r.Forward()
	if !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("got %v, want ErrOutOfBounds", err)
	}
	if r.Position != (gridmap.Coord{X: 5, Y: 2}) {
		t.Errorf("position should not change on out-of-bounds: got %v", r.Position)
	}
	if !m.HasScent(gridmap.Coord{X: 5, Y: 2}) {
		t.Error("scent not recorded at east edge")
	}
	if !r.IsLost() {
		t.Error("expected IsLost() == true after moving out of bounds")
	}
}

func TestForward_OutOfBounds_SouthEdge(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 0, gridmap.South)
	err := r.Forward()
	if !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("got %v, want ErrOutOfBounds", err)
	}
	if r.Position != (gridmap.Coord{X: 2, Y: 0}) {
		t.Errorf("position should not change on out-of-bounds: got %v", r.Position)
	}
	if !m.HasScent(gridmap.Coord{X: 2, Y: 0}) {
		t.Error("scent not recorded at south edge")
	}
	if !r.IsLost() {
		t.Error("expected IsLost() == true after moving out of bounds")
	}
}

func TestForward_OutOfBounds_WestEdge(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 0, 2, gridmap.West)
	err := r.Forward()
	if !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("got %v, want ErrOutOfBounds", err)
	}
	if r.Position != (gridmap.Coord{X: 0, Y: 2}) {
		t.Errorf("position should not change on out-of-bounds: got %v", r.Position)
	}
	if !m.HasScent(gridmap.Coord{X: 0, Y: 2}) {
		t.Error("scent not recorded at west edge")
	}
	if !r.IsLost() {
		t.Error("expected IsLost() == true after moving out of bounds")
	}
}

func TestForward_ScentPreventsOutOfBounds(t *testing.T) {
	m := newMap(t, 5, 5)
	// Pre-record a scent from a previous robot that fell off the north edge.
	if err := m.RecordScent(gridmap.Coord{X: 2, Y: 5}); err != nil {
		t.Fatalf("RecordScent: %v", err)
	}
	r := newRobot(t, m, 2, 5, gridmap.North)
	err := r.Forward()
	if err != nil {
		t.Fatalf("expected no error when scent present, got: %v", err)
	}
	// Position must be unchanged.
	if r.Position != (gridmap.Coord{X: 2, Y: 5}) {
		t.Errorf("position should not change when scent present: got %v", r.Position)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after scent prevents out of bounds move")
	}
}

func TestForward_ScentDoesNotPreventSafeMove(t *testing.T) {
	m := newMap(t, 5, 5)
	// Scent at (2,5) should not affect a robot at a different position.
	if err := m.RecordScent(gridmap.Coord{X: 2, Y: 5}); err != nil {
		t.Fatalf("RecordScent: %v", err)
	}
	r := newRobot(t, m, 2, 4, gridmap.North)
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := gridmap.Coord{X: 2, Y: 5}
	if r.Position != want {
		t.Errorf("got %v, want %v", r.Position, want)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after valid move")
	}
}

func TestForward_ScentAtCornerProtectsAllDirections(t *testing.T) {
	m := newMap(t, 5, 5)
	// Robot A falls South from corner (0,0), leaving a scent.
	rA := newRobot(t, m, 0, 0, gridmap.South)
	if err := rA.Forward(); !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("expected ErrOutOfBounds, got %v", err)
	}
	// Robot B at the same corner facing West should also be protected by the scent.
	rB := newRobot(t, m, 0, 0, gridmap.West)
	if err := rB.Forward(); err != nil {
		t.Fatalf("expected scent to prevent loss, got: %v", err)
	}
	if rB.Position != (gridmap.Coord{X: 0, Y: 0}) {
		t.Errorf("position should not change: got %v", rB.Position)
	}
	if rB.IsLost() {
		t.Error("expected IsLost() == false: scent should have protected robot at corner")
	}
}

// ── TurnLeft ──────────────────────────────────────────────────────────────────

func TestTurnLeft(t *testing.T) {
	cases := []struct {
		from, want gridmap.Direction
	}{
		{gridmap.North, gridmap.West},
		{gridmap.West, gridmap.South},
		{gridmap.South, gridmap.East},
		{gridmap.East, gridmap.North},
	}
	m := newMap(t, 5, 5)
	for _, tc := range cases {
		r := newRobot(t, m, 2, 2, tc.from)
		r.TurnLeft()
		if r.Direction != tc.want {
			t.Errorf("TurnLeft from %v: got %v, want %v", tc.from, r.Direction, tc.want)
		}
	}
}

func TestTurnLeft_FullRotation(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.North)
	for i := 0; i < 4; i++ {
		r.TurnLeft()
	}
	if r.Direction != gridmap.North {
		t.Errorf("after 4 left turns got %v, want North", r.Direction)
	}
}

// ── TurnRight ─────────────────────────────────────────────────────────────────

func TestTurnRight(t *testing.T) {
	cases := []struct {
		from, want gridmap.Direction
	}{
		{gridmap.North, gridmap.East},
		{gridmap.East, gridmap.South},
		{gridmap.South, gridmap.West},
		{gridmap.West, gridmap.North},
	}
	m := newMap(t, 5, 5)
	for _, tc := range cases {
		r := newRobot(t, m, 2, 2, tc.from)
		r.TurnRight()
		if r.Direction != tc.want {
			t.Errorf("TurnRight from %v: got %v, want %v", tc.from, r.Direction, tc.want)
		}
	}
}

func TestTurnRight_FullRotation(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.North)
	for i := 0; i < 4; i++ {
		r.TurnRight()
	}
	if r.Direction != gridmap.North {
		t.Errorf("after 4 right turns got %v, want North", r.Direction)
	}
}

// ── IsLost ────────────────────────────────────────────────────────────────────

func TestIsLost_FalseWhenWithinBounds(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 2, gridmap.North)
	if r.IsLost() {
		t.Error("expected IsLost() == false for a newly created robot")
	}
	if err := r.Forward(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.IsLost() {
		t.Error("expected IsLost() == false after a move that stays in bounds")
	}
}

func TestForward_ScentBlocksMultipleAttempts(t *testing.T) {
	m := newMap(t, 5, 5)
	// Pre-record scent at north edge so the robot is never lost.
	if err := m.RecordScent(gridmap.Coord{X: 2, Y: 5}); err != nil {
		t.Fatalf("RecordScent: %v", err)
	}
	r := newRobot(t, m, 2, 5, gridmap.North)
	for i := range 3 {
		if err := r.Forward(); err != nil {
			t.Fatalf("attempt %d: unexpected error: %v", i+1, err)
		}
		if r.Position != (gridmap.Coord{X: 2, Y: 5}) {
			t.Errorf("attempt %d: position should not change, got %v", i+1, r.Position)
		}
		if r.IsLost() {
			t.Errorf("attempt %d: robot should not be lost when scent is present", i+1)
		}
	}
}

func TestIsLost_TrueAfterMovingOutOfBounds(t *testing.T) {
	m := newMap(t, 5, 5)
	r := newRobot(t, m, 2, 5, gridmap.North)
	if err := r.Forward(); !errors.Is(err, robot.ErrOutOfBounds) {
		t.Fatalf("expected ErrOutOfBounds, got %v", err)
	}
	if !r.IsLost() {
		t.Error("expected IsLost() == true after moving out of bounds")
	}
}
