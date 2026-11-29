package robot

import (
	"fmt"

	"github.com/h0psc0tch/martianrobots/pkg/gridmap"
)

var ErrOutOfBounds = fmt.Errorf("robot is out of bounds")

// Robot represents a robot that moves around a grid map.
type Robot struct {
	workMap   *gridmap.Map
	Position  gridmap.Coord
	Direction gridmap.Direction
	lost      bool
}

func NewRobot(workMap *gridmap.Map, position gridmap.Coord, direction gridmap.Direction) (*Robot, error) {
	if workMap == nil {
		return nil, fmt.Errorf("workMap cannot be nil")
	}
	if !workMap.IsValidCoord(position) {
		return nil, fmt.Errorf("invalid position: %v", position)
	}
	if !direction.IsValid() {
		return nil, fmt.Errorf("invalid direction: %v", direction)
	}
	return &Robot{
		workMap:   workMap,
		Position:  position,
		Direction: direction,
	}, nil
}

// Forward moves the robot one step forward in the direction it is currently facing.
// If the robot would move out of bounds, it records a scent on the map
// at its current position and direction and returns an ErrOutOfBounds error.
func (r *Robot) Forward() error {

	if r.workMap.HasScent(r.Position, r.Direction) {
		return nil //skip movement if there is a scent at the current position and direction
	}

	newCoord := r.Position

	switch r.Direction {
	case gridmap.North:
		newCoord.Y += 1
	case gridmap.East:
		newCoord.X += 1
	case gridmap.South:
		newCoord.Y -= 1
	case gridmap.West:
		newCoord.X -= 1
	default:
		return nil //skip movement if the direction is invalid
	}

	//validate the new position is within the map boundaries
	if !r.workMap.IsValidCoord(newCoord) {
		r.lost = true
		r.workMap.RecordScent(r.Position, r.Direction)
		return ErrOutOfBounds
	}

	r.Position = newCoord

	return nil
}

// TurnLeft rotates the robot 90 degrees to the left (counter-clockwise).
func (r *Robot) TurnLeft() {
	r.Direction = r.Direction.RotateLeft()
}

// turnRight rotates the robot 90 degrees to the right (clockwise).
func (r *Robot) TurnRight() {
	r.Direction = r.Direction.RotateRight()
}

// IsLost returns true if the robot has moved out of bounds and is considered "lost".
func (r *Robot) IsLost() bool {
	return r.lost
}
