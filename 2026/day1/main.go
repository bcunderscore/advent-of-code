package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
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

func getTopThreeProduct(input []string) int {
	// create a map to count how many times each id appears in the list
	counts := make(map[string]int)

	// iterate over the list of ids and count
	for _, id := range input {
		counts[id]++
	}

	// find the three ids that appear most often
	var topThree [3]string
	for id := range counts {
		if counts[id] > counts[topThree[0]] {
			topThree[2] = topThree[1]
			topThree[1] = topThree[0]
			topThree[0] = id
		} else if counts[id] > counts[topThree[1]] {
			topThree[2] = topThree[1]
			topThree[1] = id
		} else if counts[id] > counts[topThree[2]] {
			topThree[2] = id
		}
	}
	// convert to int and multiply
	num0, _ := strconv.Atoi(topThree[0])
	num1, _ := strconv.Atoi(topThree[1])
	num2, _ := strconv.Atoi(topThree[2])
	return num0 * num1 * num2
}

func getBottomThreeProduct(input []string) int {
	// create a map to count how many times each id appears in the list
	counts := make(map[string]int)

	// iterate over the list of ids and count
	for _, id := range input {
		counts[id]++
	}

	// find the three ids that appear least often
	var bottomThree [3]string
	for id := range counts {
		if bottomThree[0] == "" || counts[id] < counts[bottomThree[0]] {
			bottomThree[2] = bottomThree[1]
			bottomThree[1] = bottomThree[0]
			bottomThree[0] = id
		} else if bottomThree[1] == "" || counts[id] < counts[bottomThree[1]] {
			bottomThree[2] = bottomThree[1]
			bottomThree[1] = id
		} else if bottomThree[2] == "" || counts[id] < counts[bottomThree[2]] {
			bottomThree[2] = id
		}
	}
	// convert to int and multiply
	num0, _ := strconv.Atoi(bottomThree[0])
	num1, _ := strconv.Atoi(bottomThree[1])
	num2, _ := strconv.Atoi(bottomThree[2])
	return num0 * num1 * num2
}

func main() {
	input := getInput("input.txt")
	topResult := getTopThreeProduct(input)
	fmt.Println("topResult:", topResult)
	bottomResult := getBottomThreeProduct(input)
	fmt.Println("bottomResult:", bottomResult)
}
