// https://en.wikipedia.org/wiki/Langton%27s_ant

package main

import (
	"fmt"
	"time"
)

const GRID_WIDTH = 30
const GRID_HEIGHT = 30

// right, down, left, top
var directions = [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
var arrows = []string{"\u2192", "\u2193", "\u2190", "\u2191"}

type Ant struct {
	x, y int // Position
	d    int // Direction (index of directions)
}

// true -> black
// false -> white
type Grid [][]bool

func (ant *Ant) TurnClockwise() {
	ant.d++
	if ant.d >= 4 {
		ant.d = 0
	}
}

func (ant *Ant) TurnCounterClockwise() {
	ant.d--
	if ant.d < 0 {
		ant.d = 3
	}
}

func (ant *Ant) MoveFoward() {
	dir := directions[ant.d]
	ant.x += dir[0]
	ant.y += dir[1]
}

func updateGrid(grid Grid, ant *Ant) {
	grid[ant.y][ant.x] = !grid[ant.y][ant.x]

	if grid[ant.y][ant.x] {
		ant.TurnCounterClockwise()
	} else {
		ant.TurnClockwise()
	}

	ant.MoveFoward()
}

func printGrid(grid Grid, ant *Ant) {
	fmt.Print("\033[H") // Move cursor to top-left

	reversed := false

	for i := range GRID_HEIGHT {
		for j := range GRID_WIDTH {
			// Reverse video to print white

			if !grid[i][j] && !reversed {
				// reverse
				fmt.Print("\033[7m")
				reversed = true
			} else if grid[i][j] && reversed {
				// reset
				fmt.Print("\033[0m")
				reversed = false
			}

			if i == ant.y && j == ant.x {
				fmt.Print(arrows[ant.d])

				continue
			}

			fmt.Print(" ")
		}

		fmt.Println()
	}
}

func main() {
	// Clear screen
	fmt.Print("\033[2J")

	grid := make(Grid, GRID_HEIGHT)
	for i := range GRID_HEIGHT {
		grid[i] = make([]bool, GRID_WIDTH)
	}

	ant := Ant{x: GRID_WIDTH / 2, y: GRID_HEIGHT / 2, d: 2}

	for true {
		printGrid(grid, &ant)
		updateGrid(grid, &ant)

		time.Sleep(300 * time.Millisecond)
	}
}
