package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"unicode/utf8"
)

func main() {
	sum := 0
	partTwo := 0
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		sum += InstructionFloorDecoder(text)
		partTwo += PositionDeterminator(text)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("part one: %v\n", sum)
	fmt.Printf("part two: %v", partTwo)
}

func InstructionFloorDecoder(instruction string) int {
	sum := 0
	for i := 0; i < utf8.RuneCountInString(instruction); i++ {
		if instruction[i] == '(' {
			sum++
		} else {
			sum--
		}
	}
	return sum
}

func PositionDeterminator(instruction string) int {
	sum := 0
	for i := 0; i < utf8.RuneCountInString(instruction); i++ {
		if instruction[i] == '(' {
			sum++
		} else {
			sum--
		}
		if sum == -1 {
			return i + 1
		}
	}
	return 0
}
