package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const waypoint = "roygbv"

func getInput(filename string) []string {
	// read the input file
	input, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(string(input), "")
}

func getDistanceTo(target byte, position int) (int, int) {
	// step forward one, wrapping around if at the end
	currentPosition := (position + 1) % len(waypoint)

	// if target reached immediately return distance 1 and current position
	if waypoint[currentPosition] == target {
		return 1, currentPosition
	}

	// if target not reached, use recursion to find the distance from the next position
	distance, lastPosition := getDistanceTo(target, currentPosition)

	// need to add 1 to the distance returned to account for the current step
	return distance + 1, lastPosition
}

func getProgramDistance(program []string) int {
	totalDistance := 0
	lastPosition := 0

	// iterate over each instruction and add up the distance traveled
	for _, instruction := range program {
		distance, position := getDistanceTo(instruction[0], lastPosition)
		totalDistance += distance
		lastPosition = position
	}

	return totalDistance
}

func getRearrangedProgram(program []string) []string {
	// create a map and count how many of each instruction there are
	counts := make(map[byte]int)
	for index := range program {
		counts[program[index][0]]++
	}

	rearranged := []string{}
	currentPosition := 0

	// pick whatever is furthest away each time
	for len(rearranged) < len(program) {
		var bestInstruction byte
		furthestDistance := 0

		for instruction, count := range counts {
			if count > 0 {
				distance, _ := getDistanceTo(instruction, currentPosition)
				if distance > furthestDistance {
					furthestDistance = distance
					bestInstruction = instruction
				}
			}
		}

		rearranged = append(rearranged, string(bestInstruction))
		counts[bestInstruction]--
		_, currentPosition = getDistanceTo(bestInstruction, currentPosition)
	}

	return rearranged
}

func main() {
	input := getInput("input.txt")
	totalDistance := getProgramDistance(input)
	fmt.Println("totalDistance:", totalDistance)
	totalPossibleDistance := getProgramDistance(getRearrangedProgram(input))
	fmt.Println("totalPossibleDistance:", totalPossibleDistance)
}
