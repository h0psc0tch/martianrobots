# Martian Robots
This is an implementation of the "Martian Robots" coding challenge

## Assumptions
- **Example Input None** - Assuming the first line "None", in both example input and output, is a formatting error and is not part of the expected input or output. I reached this conclusion because the lines seem to have no functional purpose and are formatted slightly differently to the other instructions.

- **Remote controller system** - I have assumed that there would be some sort of base-station on the remote planet that would provide the communication to/from earth and then relay it to the robots. Rather than have each robot communicate with earth independently.  This is represented by the `operator` package. The communicatoin pattern wasn't specified, so I made the assumption that would make my code easier to write and reason about.

## Design decisions

- **Simple approach** - A real-world remote control system for robots on a remote planet would have significant constraints to deal with. 
However, given the time constraints and the directive to not over-engineer the solution, I have chosed a simple approch that solves the basic premise programatically, but does not really represent or mimic the communication mechanisms to an off-world recipient. Some things that crossed my mind:
  - communication time to and from earth to the robots.
  - communication failures 
  - remote software updates - would this even be feasible? 

- **Nothing is thread safe!** - The challenge breif states that all robots and instructions are procesesed sequentially, and the directive was not to over-engineer the solution, so no provision has been made to ensure threadsave/concurrent operation. It would be relatovely simple to support basic concurrency using mutexes to proctect access to the shared data items (E.g. in `Map`). 


