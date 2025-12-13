package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	sumPartOne := int64(0)
	sumPartTwo := int64(0)
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := scanner.Text()
		rangesArr := strings.Split(text, `,`)
		for _, r := range rangesArr {
			rangeArr := strings.Split(r, `-`)
			lower, lowErr := strconv.ParseInt(rangeArr[0], 10, 64)
			if lowErr != nil {
				log.Fatal(lowErr)
				return
			}
			upper, uppErr := strconv.ParseInt(rangeArr[1], 10, 64)
			if uppErr != nil {
				log.Fatal(uppErr)
				return
			}

			for i := lower; i <= upper; i++ {
				istr := strconv.FormatInt(i, 10)
				if isInvalidIDPartTwo(istr) {
					sumPartTwo += i
				}
				if len(istr)%2 == 0 {
					if isInvalidID(istr) {
						sumPartOne += i
					}
				}
			}
		}
	}

	fmt.Printf("%v\n", sumPartOne)
	fmt.Printf("%v\n", sumPartTwo)
}

func isInvalidID(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	half := len(s) / 2
	return s[:half] == s[half:]
}
func isInvalidIDPartTwo(s string) bool {
	n := len(s)
	if n < 2 {
		return false
	}
	for d := 1; d <= n/2; d++ {
		if n%d == 0 {
			sub := s[:d]
			repeated := strings.Repeat(sub, n/d)
			if repeated == s {
				return true
			}
		}
	}
	return false
}
