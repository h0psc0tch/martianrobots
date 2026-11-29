package application_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/h0psc0tch/martianrobots/internal/application"
	"github.com/spf13/afero"
)

func writeInputFile(fs afero.Fs, path, content string) {
	afero.WriteFile(fs, path, []byte(content), 0644)
}

func runWithInput(t *testing.T, input string) (string, error) {
	t.Helper()
	fs := afero.NewMemMapFs()
	writeInputFile(fs, "input.txt", input)
	var buf bytes.Buffer
	err := application.Run(fs, &buf, []string{"input.txt"})
	return buf.String(), err
}

// --- Argument / file handling ---

func TestRun_NoArguments(t *testing.T) {
	fs := afero.NewMemMapFs()
	var buf bytes.Buffer
	err := application.Run(fs, &buf, []string{})
	if err == nil {
		t.Fatal("expected error for no arguments, got nil")
	}
}

func TestRun_TooManyArguments(t *testing.T) {
	fs := afero.NewMemMapFs()
	var buf bytes.Buffer
	err := application.Run(fs, &buf, []string{"a.txt", "b.txt"})
	if err == nil {
		t.Fatal("expected error for too many arguments, got nil")
	}
}

func TestRun_FileDoesNotExist(t *testing.T) {
	fs := afero.NewMemMapFs()
	var buf bytes.Buffer
	err := application.Run(fs, &buf, []string{"nonexistent.txt"})
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestRun_EmptyFile(t *testing.T) {
	_, err := runWithInput(t, "")
	if err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

// --- Input parsing errors ---

func TestRun_InvalidGridSizeFormat(t *testing.T) {
	_, err := runWithInput(t, "abc\n")
	if err == nil {
		t.Fatal("expected error for invalid grid size format, got nil")
	}
}

func TestRun_GridSizeOutOfBounds(t *testing.T) {
	_, err := runWithInput(t, "51 51\n")
	if err == nil {
		t.Fatal("expected error for grid size exceeding max, got nil")
	}
}

func TestRun_InvalidRobotPositionFormat(t *testing.T) {
	// Missing direction component
	_, err := runWithInput(t, "5 5\n1 1\nFRF\n")
	if err == nil {
		t.Fatal("expected error for invalid robot position format, got nil")
	}
}

func TestRun_InvalidRobotDirection(t *testing.T) {
	_, err := runWithInput(t, "5 5\n1 1 Q\nFRF\n")
	if err == nil {
		t.Fatal("expected error for invalid direction, got nil")
	}
}

func TestRun_InvalidCommandCharacter(t *testing.T) {
	_, err := runWithInput(t, "5 5\n1 1 E\nRFXLF\n")
	if err == nil {
		t.Fatal("expected error for unsupported command character, got nil")
	}
}

func TestRun_InstructionStringTooLong(t *testing.T) {
	// 100 'F' characters exceeds the spec limit of < 100
	cmds := strings.Repeat("F", 100)
	_, err := runWithInput(t, "5 5\n0 0 N\n"+cmds+"\n")
	if err == nil {
		t.Fatal("expected error for instruction string >= 100 characters, got nil")
	}
}

func TestRun_InstructionStringAtMaxLength(t *testing.T) {
	// 99 'F' characters is the maximum allowed; robot will hit the north wall and stop
	cmds := strings.Repeat("F", 99)
	_, err := runWithInput(t, "50 50\n0 0 N\n"+cmds+"\n")
	if err != nil {
		t.Fatalf("unexpected error for 99-character instruction string: %v", err)
	}
}

func TestRun_IncompleteInstructionSet(t *testing.T) {
	// Position line present but no following commands line
	_, err := runWithInput(t, "5 5\n1 1 E\n")
	if err == nil {
		t.Fatal("expected error for incomplete instruction set, got nil")
	}
}

// --- Happy path: output correctness ---

func TestRun_SingleRobotNoMovement(t *testing.T) {
	// Only turn commands — robot stays in place
	out, err := runWithInput(t, "5 5\n2 2 N\nRLRL\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "2 2 N\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRun_SingleRobotMovesAndStaysInBounds(t *testing.T) {
	// 1 1 E → R (now S) → F (now 1 0 S) → R (now W) → F (now 0 0 W)
	out, err := runWithInput(t, "5 5\n1 1 E\nRFRF\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "0 0 W\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRun_RobotFallsOffMap(t *testing.T) {
	// Robot at north edge commanded to go forward — falls off
	out, err := runWithInput(t, "3 3\n1 3 N\nF\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1 3 N LOST\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRun_MultipleRobotsAllSurvive(t *testing.T) {
	input := "5 5\n0 0 N\nF\n1 1 E\nF\n"
	out, err := runWithInput(t, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 output lines, got %d: %q", len(lines), out)
	}
	for _, line := range lines {
		if strings.Contains(line, "LOST") {
			t.Errorf("unexpected LOST in output line %q", line)
		}
	}
	if lines[0] != "0 1 N" {
		t.Errorf("robot 1: got %q, want %q", lines[0], "0 1 N")
	}
	if lines[1] != "2 1 E" {
		t.Errorf("robot 2: got %q, want %q", lines[1], "2 1 E")
	}
}

func TestRun_ScentSavesSubsequentRobot(t *testing.T) {
	// Robot 1 walks off the north edge of a 1x1 grid at (0,1) facing N → leaves scent
	// Robot 2 starts at the same position facing N and is commanded F → scent prevents it falling
	input := "1 1\n0 1 N\nF\n0 1 N\nF\n"
	out, err := runWithInput(t, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 output lines, got %d: %q", len(lines), out)
	}
	if !strings.Contains(lines[0], "LOST") {
		t.Errorf("expected robot 1 to be LOST, got %q", lines[0])
	}
	if strings.Contains(lines[1], "LOST") {
		t.Errorf("expected robot 2 to survive due to scent, got %q", lines[1])
	}
}

func TestRun_BlankLinesInInputTolerated(t *testing.T) {
	// Extra blank lines between instruction sets should not cause errors
	input := "5 5\n\n1 1 N\n\nF\n\n"
	out, err := runWithInput(t, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1 2 N\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRun_NoTrailingNewline(t *testing.T) {
	// Input has no trailing newline on the last line
	out, err := runWithInput(t, "5 5\n1 1 N\nF")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1 2 N\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRun_SampleFromProblemSpec(t *testing.T) {
	// Canonical sample from the Martian Robots problem specification
	input := `5 3
1 1 E
RFRFRFRF

3 2 N
FRRFLLFFRRFLL

0 3 W
LLFFFLFLFL
`
	out, err := runWithInput(t, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1 1 E\n3 3 N LOST\n2 3 S\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
