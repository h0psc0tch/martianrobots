package application

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
	"github.com/h0psc0tch/martianrobots/pkg/operator"
	"github.com/h0psc0tch/martianrobots/pkg/robot"
	"github.com/spf13/afero"
)

// Run provides the main CLI application logic for parsing a file input in the predefined martianrobots format,
// processing the supplied instructions and outputting the results.
func Run(fs afero.Fs, output io.Writer, args []string) error {

	//Perform initial validation of the input, then open the specified input file and parse the contents ready for processin.

	if len(args) != 1 {
		return fmt.Errorf("invalid number of arguments: expected 1, got %d", len(args))
	}

	inputFile := args[0]
	if _, err := fs.Stat(inputFile); os.IsNotExist(err) {
		return fmt.Errorf("input file does not exist: %s", inputFile)
	}

	f, err := fs.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %v", err)
	}
	defer f.Close()

	//Scanner allows for sequential processing of each line of the input file contents
	scanner := bufio.NewScanner(f)

	//Parse initial instruction line from the input as a coordinate that will be used as the max north-easterly coordinate of the
	//grid map and thus define the size of the grid.
	gridMax, err := extractMaxCoord(scanner)
	if err != nil {
		return err
	}

	//inialise the Map with supplied coordinates
	m, err := gridmap.NewMap(gridMax.X, gridMax.Y)
	if err != nil {
		return fmt.Errorf("failed to initialise map: %w", err)
	}

	//Parse the remaining lines from the input as robot instructions, where instructions per robot cover two lines.
	//the first line defines the starting possition of the robot and the second line defines the commands that specific
	//robot should perform
	instructions, err := extractInstructions(scanner)
	if err != nil {
		return err
	}

	//initialise a new operator using the Map, which can then be used to process the robot instructions
	op := operator.NewOperator(m)

	//execute the instructions from the input on the Map
	r, err := op.ExecuteInstructions(instructions)
	if err != nil {
		return fmt.Errorf("failed to execute instructions: %w", err)
	}

	//print the results of processing the instructions to the supplied output
	printRobots(output, r)

	return nil
}

// extractMaxCoord parses the first non-empty line from the supplied Scanner into a new instance of gridmap.Coord
// if the first non-empty line is not in the correct format, or the supplied values are out of bounds, an error is returned
func extractMaxCoord(scanner *bufio.Scanner) (gridmap.Coord, error) {
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		coord, err := parseCoord(line)
		if err != nil {
			return coord, err
		}
		if coord.X < 0 || coord.Y < 0 || coord.X > gridmap.MaxWidth || coord.Y > gridmap.MaxHeight {
			return coord, fmt.Errorf("grid size out of bounds: %v", coord)
		}
		return coord, nil

	}
	return gridmap.Coord{}, fmt.Errorf("no valid grid size found in input")
}

// extractInstructions parses the lines returned from the supplied scanner into a slice of operator.InstructionSet.
// Parse non-empty lines in the scanner as instruction set pairs:
//
//	line 1 of pair: "X Y D"  (robot start position and direction)
//	line 2 of pair: "CMDS"   (command string, one character per command)
//
// Blank lines between pairs are ignored.
// An incomplete pair (position line without a following commands line) is an error.
func extractInstructions(scanner *bufio.Scanner) ([]operator.InstructionSet, error) {

	var instructions []operator.InstructionSet
	var pendingStart *gridmap.Coord
	var pendingDir *gridmap.Direction

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if pendingStart == nil {
			start, dir, err := parseRobotPosition(line)
			if err != nil {
				return instructions, err
			}
			pendingStart = &start
			pendingDir = &dir
		} else {
			cmds, err := parseCommands(line)
			if err != nil {
				return instructions, err
			}
			instructions = append(instructions, *operator.NewInstructionSet(*pendingStart, *pendingDir, cmds))
			pendingStart = nil
			pendingDir = nil
		}
	}

	if pendingStart != nil {
		return instructions, fmt.Errorf("incomplete instruction set: position line has no following commands line")
	}

	if err := scanner.Err(); err != nil {
		return instructions, err
	}

	return instructions, nil

}

// parseCoord parses the supplied string into a new instance of gridmap.Coord
func parseCoord(s string) (gridmap.Coord, error) {
	coord, err := gridmap.CoordFromString(s)
	if err != nil {
		return gridmap.Coord{}, fmt.Errorf("failed to parse coordinate: %v", err)
	}
	return coord, nil
}

// parseRobotPosition parses a line in the format "X Y D" (e.g. "1 1 E").
func parseRobotPosition(s string) (gridmap.Coord, gridmap.Direction, error) {
	var x, y int
	var dirStr string
	n, err := fmt.Sscanf(s, "%d %d %s", &x, &y, &dirStr)
	if err != nil || n != 3 || fmt.Sprintf("%d %d %s", x, y, dirStr) != s {
		return gridmap.Coord{}, gridmap.Invalid, fmt.Errorf("invalid robot position format %q: expected \"x y D\"", s)
	}
	dir := gridmap.DirectionFromString(dirStr)
	if !dir.IsValid() {
		return gridmap.Coord{}, gridmap.Invalid, fmt.Errorf("invalid direction %q in %q", dirStr, s)
	}
	return gridmap.Coord{X: x, Y: y}, dir, nil
}

// parseCommands converts a command string (e.g. "RFRFLF") into a slice of single-character command strings.
// Returns an error if the string exceeds 99 characters or if any character is not a supported command.
func parseCommands(s string) ([]string, error) {
	if len(s) >= 100 {
		return nil, fmt.Errorf("instruction string too long: %d characters (max 99)", len(s))
	}
	cmds := make([]string, 0, len(s))
	for _, c := range s {
		cmd := string(c)
		if !operator.IsValidCommand(cmd) {
			return nil, fmt.Errorf("unsupported command character %q in %q", cmd, s)
		}
		cmds = append(cmds, cmd)
	}
	return cmds, nil
}

// printRobots writes the supplied slice of robots in a standard sequential format to the supplied io.Writer
func printRobots(output io.Writer, robots []robot.Robot) {

	for _, r := range robots {

		if r.IsLost() {
			fmt.Fprintf(output, "%d %d %s LOST\n", r.Position.X, r.Position.Y, r.Direction)
			continue
		}

		fmt.Fprintf(output, "%d %d %s\n", r.Position.X, r.Position.Y, r.Direction)

	}

}
