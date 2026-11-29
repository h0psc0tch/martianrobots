package operator

import (
	"errors"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
	"github.com/h0psc0tch/martianrobots/pkg/robot"
)

// list of commands supported by the operator,
// each command is associated with a function that peforms the command on the robot
// Add new commands here as needed
var commands = map[string]func(*robot.Robot) error{
	"F": forward,
	"L": turnLeft,
	"R": turnRight,
}

func forward(r *robot.Robot) error {
	return r.Forward()
}

func turnLeft(r *robot.Robot) error {
	r.TurnLeft()
	return nil
}

func turnRight(r *robot.Robot) error {
	r.TurnRight()
	return nil
}

// InstructionSet represents the starting location of a robot on a grid-based Map as well asa commands
// that the robot should perform sequentiall from that location.
type InstructionSet struct {
	start     gridmap.Coord
	direction gridmap.Direction
	commands  []string
}

func NewInstructionSet(start gridmap.Coord, direction gridmap.Direction, commands []string) *InstructionSet {
	return &InstructionSet{
		start:     start,
		direction: direction,
		commands:  commands,
	}
}

// Operator provides logic for orchestrating robot movements around a grid-based Map.
type Operator struct {
	workingMap *gridmap.Map
}

// IsValidCommand reports whether cmd is a supported command character.
func IsValidCommand(cmd string) bool {
	_, ok := commands[cmd]
	return ok
}

// NewOperator creates a new instance of Operator that can be used to execute robot InstructionSets against the supplied Map.
func NewOperator(workingMap *gridmap.Map) *Operator {
	return &Operator{
		workingMap: workingMap,
	}
}

// ExecuteInstructions processes the supplied InstructionSets agains the Operators Map
// the resultant state of the robots is returned as []robot.Robot where each instance represents
// one of the robots on the map
func (o *Operator) ExecuteInstructions(instructions []InstructionSet) ([]robot.Robot, error) {
	var results []robot.Robot

	for _, instructionSet := range instructions {

		r, err := robot.NewRobot(o.workingMap, instructionSet.start, instructionSet.direction)
		if err != nil {
			return results, err
		}

		//iterate over commands in string
		for _, cmd := range instructionSet.commands {

			//if the command exists/is configured, execute it.
			//if not skip to the next command
			if commandFunc, exists := commands[cmd]; exists {
				err := commandFunc(r)
				if err != nil {

					// the only expected error is ErrOutOfBounds, which indicates the robot has moved off the map.
					// In this case, we want to skip the rest of the commands for this robot and move on to the next robot.
					if errors.Is(err, robot.ErrOutOfBounds) {
						break
					}
					return results, err
				}
			}
		}

		results = append(results, *r)

	}
	return results, nil
}
