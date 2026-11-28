package gridmap

import "fmt"

const (
	MaxWidth  = 50
	MaxHeight = 50
)

// Coord represents a coordinate on the map
type Coord struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// CoordFromString parses a string in the format "x,y" and returns a Coord.
// Returns an error if the input does not match the expected format.
func CoordFromString(s string) (Coord, error) {
	var c Coord
	n, err := fmt.Sscanf(s, "%d,%d", &c.X, &c.Y)
	if err != nil || n != 2 || fmt.Sprintf("%d,%d", c.X, c.Y) != s {
		return Coord{}, fmt.Errorf("invalid coord format %q: expected \"x,y\"", s)
	}
	return c, nil
}

type Direction string

const (
	Invalid Direction = ""
	North   Direction = "N"
	East    Direction = "E"
	South   Direction = "S"
	West    Direction = "W"
)

// DirectionFromString converts a string to a Direction type.
func DirectionFromString(s string) Direction {
	switch s {
	case "N":
		return North
	case "E":
		return East
	case "S":
		return South
	case "W":
		return West
	default:
		return Invalid
	}
}

func (d Direction) String() string {
	switch d {
	case North:
		return "N"
	case East:
		return "E"
	case South:
		return "S"
	case West:
		return "W"
	default:
		return "Invalid"
	}
}

func (d Direction) IsValid() bool {
	switch d {
	case North, East, South, West:
		return true
	default:
		return false
	}
}

func (d Direction) RotateLeft() Direction {
	switch d {
	case North:
		return West
	case West:
		return South
	case South:
		return East
	case East:
		return North
	default:
		return Invalid
	}
}

func (d Direction) RotateRight() Direction {
	switch d {
	case North:
		return East
	case East:
		return South
	case South:
		return West
	case West:
		return North
	default:
		return Invalid
	}
}

// Scent represents a scent left by a robot that has "fallen" off the map
// at a specific coordinate and direction
type Scent struct {
	Coord Coord     `json:"coord"`
	Dir   Direction `json:"dir"`
}

// Map represents the martian surface as a grid.
// not thread safe.
type Map struct {
	MaxX int `json:"max_x"`
	MaxY int `json:"max_y"`

	Scents map[Coord]map[Direction]struct{} `json:"scents"`
}

// NewMap creates a new Map with the given width and height.
// Returns an error if either width or height is larger than the maximum allowed values.
func NewMap(width, height int) (*Map, error) {

	if width < 0 || width > MaxWidth {
		return nil, fmt.Errorf("width must be between 0 and %d", MaxWidth)
	}
	if height < 0 || height > MaxHeight {
		return nil, fmt.Errorf("height must be between 0 and %d", MaxHeight)
	}

	return &Map{
		MaxX:   width,
		MaxY:   height,
		Scents: make(map[Coord]map[Direction]struct{}),
	}, nil
}

// IsValidCoord checks if the given coordinate is within the bounds of the map.
func (m *Map) IsValidCoord(coord Coord) bool {
	if coord.X < 0 || coord.X > m.MaxX || coord.Y < 0 || coord.Y > m.MaxY {
		return false
	}
	return true
}

// RecordScent records a scent at the given coordinate and direction.
// Returns an error if the coordinate is invalid.
func (m *Map) RecordScent(coord Coord, dir Direction) error {
	if !m.IsValidCoord(coord) {
		return fmt.Errorf("invalid coordinate: %v", coord)
	}
	if !dir.IsValid() {
		return fmt.Errorf("invalid direction: %v", dir)
	}
	if m.Scents[coord] == nil {
		m.Scents[coord] = make(map[Direction]struct{})
	}
	m.Scents[coord][dir] = struct{}{}
	return nil
}

// HasScent checks if there is a scent at the given coordinate and direction.
// Returns false if the coordinate or direction is invalid,
// or if there is no scent at that location with the specified direction.
func (m *Map) HasScent(coord Coord, dir Direction) bool {
	if !m.IsValidCoord(coord) {
		return false
	}

	if !dir.IsValid() {
		return false
	}

	scents, ok := m.Scents[coord]
	if !ok {
		return false
	}

	_, exists := scents[dir]
	return exists
}
