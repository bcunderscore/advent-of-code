package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func getInput(filename string) []string {
	// read the input file
	input, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(string(input), "\n")
}

type Point struct {
	X, Y int
}

func getTreePositions(grid []string) (map[Point]bool, []Point) {
	treeMap := make(map[Point]bool)
	treeSlice := []Point{}

	// for every row
	for rowIndex, row := range grid {
		// for every slot on the row
		for slotIndex, slot := range row {
			// if the slot is a tree
			if slot == '#' {
				// add the position to the map and slice
				treeMap[Point{slotIndex, rowIndex}] = true
				treeSlice = append(treeSlice, Point{slotIndex, rowIndex})
			}
		}
	}

	return treeMap, treeSlice
}

func isSquare(treeMap map[Point]bool, treeA Point, treeB Point, turned Point) bool {
	// find the other two corners of the square
	cornerC := Point{treeB.X + turned.X, treeB.Y + turned.Y}
	cornerD := Point{treeA.X + turned.X, treeA.Y + turned.Y}

	// if both corners are trees then its a square
	return treeMap[cornerC] && treeMap[cornerD]
}

func getTotalSquareCount(grid []string, includeRotated bool) int {
	treeMap, treeSlice := getTreePositions(grid)

	totalSquareCount := 0

	// for each tree
	for index, treeA := range treeSlice {
		// and every following tree
		for _, treeB := range treeSlice[index+1:] {
			// find out how far across and down it is from treeA to treeB
			step := Point{treeB.X - treeA.X, treeB.Y - treeA.Y}

			// regular squares only have straight sides so skip diagonal steps
			if !includeRotated && step.X != 0 && step.Y != 0 {
				continue
			}

			// turn it 90 degrees
			turned := Point{-step.Y, step.X}

			if isSquare(treeMap, treeA, treeB, turned) {
				totalSquareCount++
			}

			// turn it the other way
			turned = Point{-turned.X, -turned.Y}

			if isSquare(treeMap, treeA, treeB, turned) {
				totalSquareCount++
			}
		}
	}

	// divide by 4 because each square has 4 sides and every side finds the square once
	return totalSquareCount / 4
}

func main() {
	grid := getInput("input.txt")
	totalSquareCount := getTotalSquareCount(grid, false)
	fmt.Println("Total Count:", totalSquareCount)
	totalSquaresIncludingRotated := getTotalSquareCount(grid, true)
	fmt.Println("Total Count Including Rotated:", totalSquaresIncludingRotated)
}
