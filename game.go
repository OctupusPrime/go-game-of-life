package main

import "math/rand"

type Game struct {
	stage      [][]bool
	nextStage  [][]bool
	iterations int
	cols       int
	rows       int
	renderer   []byte
}

func (game *Game) Initialize(rows int, cols int, seed int64, lifeChance int) {
	rd := rand.New(rand.NewSource(seed))

	grid := make([][]bool, rows)
	nextGrid := make([][]bool, rows)

	for x := range grid {
		grid[x] = make([]bool, cols)
		nextGrid[x] = make([]bool, cols)

		for y := range grid[x] {
			if lifeChance > rd.Intn(100) {
				grid[x][y] = true
			}
		}
	}

	*game = Game{
		stage:      grid,
		nextStage:  nextGrid,
		iterations: 0,
		rows:       rows,
		cols:       cols,
		// *2 bcs each cell need to have 2 elements of (val + ' '). And +1 bcs of \n
		renderer: make([]byte, 0, rows*(cols*2+1)),
	}
}

func (game *Game) Tick() {

	for x := range game.stage {
		for y, alive := range game.stage[x] {
			cellNeighbours := game.GetCellNeighbours(x, y)

			if alive && (cellNeighbours < 2 || cellNeighbours > 3) {
				game.nextStage[x][y] = false
			} else if alive && (cellNeighbours == 2 || cellNeighbours == 3) {
				game.nextStage[x][y] = true
			} else if !alive && cellNeighbours == 3 {
				game.nextStage[x][y] = true
			} else {
				game.nextStage[x][y] = false
			}
		}
	}

	game.stage, game.nextStage = game.nextStage, game.stage
	game.iterations++
}

func (game Game) GetCellNeighbours(x int, y int) int {
	rowPositions := [3]int{-1, 0, 1}
	colPositions := [3]int{-1, 0, 1}

	neighbours := 0

	for _, rowPos := range rowPositions {
		for _, colPos := range colPositions {
			// position of current cell
			if rowPos == 0 && colPos == 0 {
				continue
			}

			neighbourX := rowPos + x
			neighbourY := colPos + y

			// position of cell out of bouce
			if neighbourX < 0 || neighbourY < 0 {
				continue
			}
			if neighbourX >= game.rows || neighbourY >= game.cols {
				continue
			}

			if game.stage[neighbourX][neighbourY] == true {
				neighbours++
			}
		}
	}

	return neighbours
}

func (game Game) String() string {
	// clearing previous bytes array
	game.renderer = game.renderer[:0]

	for x := range game.stage {
		for _, val := range game.stage[x] {
			if val == true {
				game.renderer = append(game.renderer, '#', ' ')
			} else {
				game.renderer = append(game.renderer, '.', ' ')
			}
		}

		game.renderer = append(game.renderer, '\n')
	}

	return string(game.renderer)
}
