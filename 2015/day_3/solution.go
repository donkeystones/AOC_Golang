package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"unicode/utf8"
)

func main() {
	sumPartOne := 0
	sumPartTwo := 0
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		sumPartOne += housesRecievingOnePresent(text)
	}

	fmt.Printf("Part one: %v\n", sumPartOne)
	fmt.Printf("Part two: %v", sumPartTwo)

}

func housesRecievingOnePresent(routeInstructions string) int {
	houses := 0
	x := 0
	y := 0
	var coords []string
	coords = append(coords, fmt.Sprintf("%d,%d", x, y))
	for i := 0; i < utf8.RuneCountInString(routeInstructions); i++ {
		switch routeInstructions[i] {
		case 'v':
			y -= 1
		case '<':
			x -= 1
		case '^':
			y += 1
		case '>':
			x += 1
		}
		coords = append(coords, fmt.Sprintf("%d,%d", x, y))
	}

	houses = countUniqueStrings(coords)

	return houses
}

func countUniqueStrings(input []string) int {
	var temp []string
	temp = append(temp, input[0])
	for i := 1; i < len(input); i++ {
		found := false
		for j := 0; j < len(temp); j++ {
			if temp[j] == input[i] {
				found = true
			}
		}
		if !found {
			temp = append(temp, input[i])
		}
	}
	return len(temp)
}
