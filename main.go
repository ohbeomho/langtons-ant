// https://en.wikipedia.org/wiki/Langton%27s_ant

package main

import (
	"fmt"
	"strings"
	"time"
)

const GRID_WIDTH = 80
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
	var output strings.Builder

	output.WriteString("\033[H") // Move cursor to top-left

	reversed := false

	for i := range GRID_HEIGHT {
		for j := range GRID_WIDTH {
			// Reverse video to print white

			if !grid[i][j] && !reversed {
				// reverse
				output.WriteString("\033[7m")
				reversed = true
			} else if grid[i][j] && reversed {
				// reset
				output.WriteString("\033[0m")
				reversed = false
			}

			if i == ant.y && j == ant.x {
				output.WriteString(arrows[ant.d])

				continue
			}

			output.WriteString(" ")
		}

		output.WriteString("\n")
	}

	fmt.Print(output.String())
}

func main() {
	grid := make(Grid, GRID_HEIGHT)
	for i := range GRID_HEIGHT {
		grid[i] = make([]bool, GRID_WIDTH)
	}

	ant := Ant{x: GRID_WIDTH / 2, y: GRID_HEIGHT / 2, d: 2}

	// Clear screen
	fmt.Print("\033[2J")

	for true {

		printGrid(grid, &ant)
		updateGrid(grid, &ant)

		if ant.x >= GRID_WIDTH || ant.x < 0 || ant.y >= GRID_HEIGHT || ant.y < 0 {
			break
		}

		time.Sleep(50 * time.Millisecond)
	}
}
