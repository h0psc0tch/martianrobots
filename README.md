# Martian Robots
This is an implementation of the "Martian Robots" coding challenge using go (see [go.dev](https://go.dev/))

- [Installation](#installation)
  - [go install](#go-install)
  - [Precompiled binaries](#precompiled-binaries)
  - [Build from source](#build-from-source)
  - [Running tests](#running-tests)
- [Usage](#usage)
  - [Input format](#input-format)
  - [Output](#output)
  - [Example](#example)
- [Assumptions](#assumptions)
- [Design decisions](#design-decisions)

## Installation

If you have go installed, the simplest approach is to use `go install`

Alternatively pre-compiled binaries are available for most operating systems.

### go install

```sh
go install github.com/h0psc0tch/martianrobots/cmd/martianrobots@latest
```

**Note:** Ensure your Go binary directory (`$(go env GOPATH)/bin`) is included in your `PATH` so the installed binary can be found.

### Precompiled binaries

Precompiled binaries for Linux, macOS, and Windows are available on the [releases page](https://github.com/h0psc0tch/martianrobots/releases). Download the archive for your platform, extract it, and place the binary somewhere on your `PATH`.

**macOS quarantine:** macOS may block the binary because it was downloaded from the internet. To remove the quarantine attribute:

```sh
xattr -d com.apple.quarantine martianrobots
```


### Build from source

Clone the repository:

```sh
git clone https://github.com/h0psc0tch/martianrobots.git
cd martianrobots
```

Build the binary:

```sh
# With Make
make build

# Without Make
go build -o bin/martianrobots ./cmd/martianrobots

```

The compiled binary will be placed at `bin/martianrobots`.

### Running tests

Clone the repository:

```sh
git clone https://github.com/h0psc0tch/martianrobots.git
cd martianrobots
```

run tests:

```sh
# With Make
make test

# Without Make
go test  ./...

```


## Usage

`martianrobots` reads robot instructions from an input file and outputs each robot's final position on the Martian surface.

```sh
martianrobots <input_file>
```

### Input format

The input file has three parts:

1. **Grid size** — a single line defining the upper-right coordinate of the rectangular grid (lower-left is always `0 0`):
   ```
   X Y
   ```
   Both values must be between `0` and `50`.

2. **Robot instructions** — one robot per pair of lines. Blank lines between pairs are ignored:
   ```
   X Y D       ← starting position and facing direction (N, E, S, W)
   COMMANDS    ← sequence of commands: F (forward), L (turn left), R (turn right)
   ```

### Output

One line per robot showing its final position and direction. If a robot moves off the grid it is marked `LOST` at its last valid position:

```
X Y D
X Y D LOST
```

### Example

Given `input.txt`:
```
5 3
1 1 E
RFRFRFRF

3 2 N
FRRFLLFFRRFLL

0 3 W
LLFFFLFLFL
```

Run:
```sh
# With Make (build first)
make build
./bin/martianrobots input.txt

# Without Make
go build -o bin/martianrobots ./cmd/martianrobots
./bin/martianrobots input.txt
```

Output:
```
1 1 E
3 3 N LOST
2 3 S
```

> **Note:** When a robot falls off the grid it leaves a "scent" at its last position. Subsequent robots that would move off the grid from the same position in the same direction will ignore that command, preventing them from being lost.

## Assumptions
- **Example Input None** - Assuming the first line "None", in both example input and output, is a formatting error and is not part of the expected input or output. I reached this conclusion because the lines seem to have no functional purpose and are formatted slightly differently to the other instructions.

- **Remote controller system** - I have assumed that there would be some sort of base-station on the remote planet that would provide the communication to/from earth and then relay it to the robots. Rather than have each robot communicate with earth independently.  This is represented by the `operator` package. The communication pattern wasn't specified, so I made the assumption that would make my code easier to write and reason about.

## Design decisions

- **Simple approach** - A real-world remote control system for robots on a remote planet would have significant constraints to deal with. 
However, given the time constraints and the directive to not over-engineer the solution, I have chose a simple approach that solves the basic premise programmatically, but does not really represent or mimic the communication mechanisms to an off-world recipient. Some things that crossed my mind:
  - communication time to and from earth to the robots.
  - communication failures 
  - remote software updates - would this even be feasible? 

- **Error handling** - In the initialisation stages the idea is to fail fast and provide quick feedback. Once instructions have been "sent" to the `operator` the approach is to prioritise continue-on-error. Whilst this might seem inconsistent or contradictory, it made sense to me because you want to validate the data before it leaves earth, but once on a remote planet, you would want things to keep going as much as you can, rather than rely on another round-trip communication back to earth to report & correct. 

- **Nothing is thread safe!** - The challenge brief states that all robots and instructions are processed sequentially, and the directive was not to over-engineer the solution, so no provision has been made to ensure thread-safe/concurrent operation. It would be relatively simple to support basic concurrency using mutexes to protect access to the shared data items (E.g. in `Map`). 

- **Line endings on different operating systems** - Handling of the different line endings for different operating systems has not been implemented. There are some edge cases on windows with BOM characters, for example. If this was going to be widely distributed as a real world CLI, this would need reviewing. 


