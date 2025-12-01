package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	sumPartOne := 0
	sumPartTwo := 0
	dial := 50
	direction := 'U'
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		direction = rune(text[0])
		numberstr := text[1:]
		number, err := strconv.Atoi(numberstr)
		if err != nil {
			log.Fatal(err)
			break
		}
		sumPartTwo += calculateOverPass(dial, number, direction)
		if direction == 'L' {
			dial -= number
		} else {
			dial += number
		}

		dial = ((dial % 100) + 100) % 100

		if dial == 0 {
			sumPartOne++
			sumPartTwo++
			log.Printf("Dial: %d, %s", dial, string(direction))
		}

		//log.Printf("Dial: %d, %s", dial, string(direction))
	}

	fmt.Printf("Part one: %v\n", sumPartOne)
	fmt.Printf("Part two: %v\n", sumPartTwo)
}

func calculateOverPass(dial, number int, dir rune) int {
	overpass := 0
	if dir == 'L' {
		if number-dial > 99 {
			overpass++
			overpass += (number - dial) / 100
		} else {
			overpass++
		}
	} else {
		if number+dial > 99 {
			overpass += (number + dial) / 100
		}
	}

	return overpass
}
