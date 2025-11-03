# Conway's Game of Life

A terminal-based implementation of Conway's Game of Life written in Go, featuring real-time memory monitoring and optimized performance.

## Overview

Conway's Game of Life is a cellular automaton devised by mathematician John Horton Conway. It's a zero-player game where the evolution is determined by its initial state, requiring no further input. The game consists of a grid of cells which, based on a few mathematical rules, can live, die, or multiply.

## Rules

The universe of the Game of Life is an infinite, two-dimensional orthogonal grid of square cells, each of which is in one of two possible states: alive (`#`) or dead (`.`). Every cell interacts with its eight neighbors according to these rules:

1. **Underpopulation**: Any live cell with fewer than two live neighbors dies
2. **Survival**: Any live cell with two or three live neighbors lives on to the next generation
3. **Overpopulation**: Any live cell with more than three live neighbors dies
4. **Reproduction**: Any dead cell with exactly three live neighbors becomes a live cell

## Features

- 🎮 Real-time Conway's Game of Life simulation
- 📊 Live memory usage monitoring (Alloc, TotalAlloc, Sys, NumGC)
- ⚡ Optimized performance with pre-allocated buffers
- 🎲 Randomized initial state generation
- 🔄 Configurable grid size and life probability
- 📺 Clear terminal display with iteration counter

## Installation

### Option 1: Build and Run

```bash
# Clone or download the project
cd game-of-life

# Build the executable
go build -o game-of-life .

# Run the executable
./game-of-life
```

### Option 2: Direct Run

```bash
# Run directly with Go
go run .
```

## Project Structure

```
game-of-life/
├── main.go     # Main application loop and memory monitoring
├── game.go     # Game logic, rules, and rendering
├── go.mod      # Go module definition
└── README.md   # This file
```

## Configuration

The game can be configured by modifying the initialization parameters in `main.go`:

```go
game.Initialize(50, 50, time.Now().UnixNano(), 30)
//              ↑   ↑        ↑                  ↑
//            rows cols   random seed      life chance %
```

- **Rows/Cols**: Grid dimensions (50x50 default)
- **Seed**: Random seed for initial state generation
- **Life Chance**: Percentage chance for each cell to start alive (30% default)

## Performance Optimizations

This implementation includes several performance optimizations:

- **Double Buffering**: Uses pre-allocated grids to avoid memory allocation during game loop
- **Byte Array Rendering**: Efficient string rendering using byte slices
- **Memory Reuse**: Renderer buffer is reused across iterations
- **Bounds Checking**: Optimized neighbor counting with early boundary checks

## Memory Monitoring

The application displays real-time memory statistics:

- **Alloc**: Currently allocated memory (KB)
- **TotalAlloc**: Total cumulative allocations since start (KB)
- **Sys**: Memory obtained from OS (KB)
- **NumGC**: Number of garbage collection runs

## Controls

- **Ctrl+C**: Exit the application

## Example Output

```
Conway's Game of Life | Iteration: 42
Alloc = 156 KB, TotalAlloc = 2340 KB, Sys = 8192 KB, NumGC = 3

# . . # . . . # # .
. # # . . # . . . #
. . . . # # # . . .
# # . . . . . . # #
. . . # . . # # # .
# . # # # . . . . .
. . . . . . # . # .
# # . # . # . # . .
. . # . . . . . # #
```

## Technical Details

- **Language**: Go 1.19+
- **Dependencies**: Standard library only
- **Platform**: Cross-platform (Windows, macOS, Linux)
- **Performance**: ~400ms between iterations (configurable)

## Algorithm Complexity

- **Time Complexity**: O(rows × cols) per iteration
- **Space Complexity**: O(rows × cols) for the grid storage

## License

This project is open source and available under the MIT License.
