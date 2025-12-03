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
	dial2 := 50
	dir2 := 0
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
		if direction == 'L' {
			dir2 = -1
			dial -= number
		} else {
			dir2 = 1
			dial += number
		}
		for range number {
			dial2 += dir2
			if dial2 > 99 {
				dial2 = 0
			}
			if dial2 < 0 {
				dial2 = 99
			}
			if dial2 == 0 {
				sumPartTwo++
			}
		}
		dial = ((dial % 100) + 100) % 100

		if dial == 0 {
			sumPartOne++
		}
	}

	fmt.Printf("Part one: %v\n", sumPartOne)
	fmt.Printf("Part two: %v\n", sumPartTwo)
}
