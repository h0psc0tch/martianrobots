package operator_test

import (
	"testing"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
	"github.com/h0psc0tch/martianrobots/pkg/operator"
)

// helpers

func newMap(t *testing.T, w, h int) *gridmap.Map {
	t.Helper()
	m, err := gridmap.NewMap(w, h)
	if err != nil {
		t.Fatalf("NewMap(%d,%d): %v", w, h, err)
	}
	return m
}

func newOperator(t *testing.T, w, h int) (*operator.Operator, *gridmap.Map) {
	t.Helper()
	m := newMap(t, w, h)
	return operator.NewOperator(m), m
}

func instructionSet(x, y int, dir gridmap.Direction, cmds ...string) operator.InstructionSet {
	return *operator.NewInstructionSet(gridmap.Coord{X: x, Y: y}, dir, cmds)
}

// ── Empty / trivial inputs ─────────────────────────────────────────────────────

func TestExecuteInstructions_EmptyInstructions(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestExecuteInstructions_EmptyCommandList(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 2, gridmap.North),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Position != (gridmap.Coord{X: 2, Y: 2}) {
		t.Errorf("position: got %v, want {2 2}", results[0].Position)
	}
	if results[0].Direction != gridmap.North {
		t.Errorf("direction: got %v, want North", results[0].Direction)
	}
}

// ── Single robot, basic commands ───────────────────────────────────────────────

func TestExecuteInstructions_SingleForward(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 2, gridmap.North, "F"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	want := gridmap.Coord{X: 2, Y: 3}
	if results[0].Position != want {
		t.Errorf("position: got %v, want %v", results[0].Position, want)
	}
}

func TestExecuteInstructions_CommandSequence(t *testing.T) {
	// Start (1,1,E), F -> (2,1,E), L -> (2,1,N), F -> (2,2,N), R -> (2,2,E)
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(1, 1, gridmap.East, "F", "L", "F", "R"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Position != (gridmap.Coord{X: 2, Y: 2}) {
		t.Errorf("position: got %v, want {2 2}", results[0].Position)
	}
	if results[0].Direction != gridmap.East {
		t.Errorf("direction: got %v, want East", results[0].Direction)
	}
}

// ── Unknown command is skipped ─────────────────────────────────────────────────

func TestExecuteInstructions_UnknownCommandSkipped(t *testing.T) {
	// "X" is not a known command; robot should still execute "F" and end at (2,3)
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 2, gridmap.North, "X", "F"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	want := gridmap.Coord{X: 2, Y: 3}
	if results[0].Position != want {
		t.Errorf("position: got %v, want %v", results[0].Position, want)
	}
}

// ── Multiple robots ────────────────────────────────────────────────────────────

func TestExecuteInstructions_MultipleRobots(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(0, 0, gridmap.North, "F"),
		instructionSet(5, 5, gridmap.South, "F"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Position != (gridmap.Coord{X: 0, Y: 1}) {
		t.Errorf("robot 0 position: got %v, want {0 1}", results[0].Position)
	}
	if results[1].Position != (gridmap.Coord{X: 5, Y: 4}) {
		t.Errorf("robot 1 position: got %v, want {5 4}", results[1].Position)
	}
}

// ── Out-of-bounds: robot is included in results ────────────────────────────────

func TestExecuteInstructions_OutOfBounds_IncludedInResults(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	// Robot at north edge, F will take it out of bounds
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 5, gridmap.North, "F"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result (lost robot included), got %d", len(results))
	}
	// Robot stays at last valid position
	if results[0].Position != (gridmap.Coord{X: 2, Y: 5}) {
		t.Errorf("position: got %v, want {2 5}", results[0].Position)
	}
	if results[0].Direction != gridmap.North {
		t.Errorf("direction: got %v, want North", results[0].Direction)
	}
}

func TestExecuteInstructions_OutOfBounds_RemainingCommandsSkipped(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	// F causes out-of-bounds; subsequent L should not execute
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 5, gridmap.North, "F", "L"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	// Direction must still be North (L was not executed)
	if results[0].Direction != gridmap.North {
		t.Errorf("direction: got %v, want North (L should not have executed)", results[0].Direction)
	}
}

func TestExecuteInstructions_OutOfBounds_SubsequentRobotsStillExecute(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 5, gridmap.North, "F"), // falls off
		instructionSet(0, 0, gridmap.East, "F"),  // should still execute
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[1].Position != (gridmap.Coord{X: 1, Y: 0}) {
		t.Errorf("robot 1 position: got %v, want {1 0}", results[1].Position)
	}
}

// ── Scent interaction ──────────────────────────────────────────────────────────

func TestExecuteInstructions_ScentSavesSecondRobot(t *testing.T) {
	op, m := newOperator(t, 5, 5)

	// Robot 1 falls off the north edge, leaving a scent at (2,5,N)
	// Robot 2 starts at the same position/direction; scent prevents it from falling
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(2, 5, gridmap.North, "F"), // falls, leaves scent
		instructionSet(2, 5, gridmap.North, "F"), // saved by scent, stays at (2,5)
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	// Scent was recorded
	if !m.HasScent(gridmap.Coord{X: 2, Y: 5}, gridmap.North) {
		t.Error("expected scent at (2,5,N)")
	}
	// Both robots are at (2,5)
	if results[0].Position != (gridmap.Coord{X: 2, Y: 5}) {
		t.Errorf("robot 0 position: got %v, want {2 5}", results[0].Position)
	}
	if results[1].Position != (gridmap.Coord{X: 2, Y: 5}) {
		t.Errorf("robot 1 position: got %v, want {2 5}", results[1].Position)
	}
}

// ── Error propagation ──────────────────────────────────────────────────────────

func TestExecuteInstructions_InvalidStartPosition_ReturnsError(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	_, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(99, 99, gridmap.North, "F"), // off-map start
	})
	if err == nil {
		t.Fatal("expected error for invalid start position, got nil")
	}
}

func TestExecuteInstructions_InvalidStartPosition_ReturnsPartialResults(t *testing.T) {
	op, _ := newOperator(t, 5, 5)
	// Robot 0 succeeds, robot 1 has an invalid start
	results, err := op.ExecuteInstructions([]operator.InstructionSet{
		instructionSet(0, 0, gridmap.North, "F"),
		instructionSet(99, 99, gridmap.North, "F"),
	})
	if err == nil {
		t.Fatal("expected error for invalid start position, got nil")
	}
	if len(results) != 1 {
		t.Errorf("expected 1 partial result before error, got %d", len(results))
	}
}
