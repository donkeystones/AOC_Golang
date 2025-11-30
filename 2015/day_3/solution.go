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
		coordsPart1 := getCoordsPart1(text)
		coordsPart2 := getCoordsPart2(text)
		sumPartOne += countUniqueStrings(coordsPart1)
		sumPartTwo += countUniqueStrings(coordsPart2)
	}

	fmt.Printf("Part one: %v\n", sumPartOne)
	fmt.Printf("Part two: %v", sumPartTwo)

}

func getCoordsPart1(routeInstructions string) []string {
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
	return coords
}

type SantaLocation struct {
	x, y int
}

func getCoordsPart2(routeInstructions string) []string {
	var sc1, sc2 SantaLocation
	sc1.x = 0
	sc1.y = 0
	sc2.x = 0
	sc2.y = 0
	var coordsSanta1 []string
	var coordsSanta2 []string
	coordsSanta1 = append(coordsSanta1, fmt.Sprintf("%d,%d", sc1.x, sc1.y))
	coordsSanta2 = append(coordsSanta2, fmt.Sprintf("%d,%d", sc2.x, sc2.y))
	for i := 0; i < utf8.RuneCountInString(routeInstructions); i++ {
		if i%2 == 0 {
			moveSantaWithInstruction(&sc1, rune(routeInstructions[i]))
			coordsSanta1 = append(coordsSanta1, fmt.Sprintf("%d,%d", sc1.x, sc1.y))
		} else {
			moveSantaWithInstruction(&sc2, rune(routeInstructions[i]))
			coordsSanta2 = append(coordsSanta2, fmt.Sprintf("%d,%d", sc2.x, sc2.y))
		}
	}
	coordsSanta1 = append(coordsSanta1, coordsSanta2...)
	return coordsSanta1
}

func moveSantaWithInstruction(sc *SantaLocation, instr rune) {
	switch instr {
	case 'v':
		sc.y -= 1
	case '<':
		sc.x -= 1
	case '^':
		sc.y += 1
	case '>':
		sc.x += 1
	}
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
