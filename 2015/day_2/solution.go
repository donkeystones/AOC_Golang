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
		m := ParseLWH(text)
		sumPartOne += CalcSquareFeetWrapPaperWithSlack(m)
		sumPartTwo += CalculateRibbon(m)
	}

	fmt.Printf("Part one: %v\n", sumPartOne)
	fmt.Printf("Part two: %v", sumPartTwo)

}

type Measures struct {
	l, w, h int
}

func ParseLWH(str string) Measures {
	var m Measures
	strArr := strings.Split(str, `x`)
	l, err := strconv.Atoi(strArr[0])
	if err != nil {
		log.Fatal(err)
	}
	w, err := strconv.Atoi(strArr[1])
	if err != nil {
		log.Fatal(err)
	}
	h, err := strconv.Atoi(strArr[2])
	if err != nil {
		log.Fatal(err)
	}
	m.l = l
	m.w = w
	m.h = h
	return m
}

func CalculateRibbon(m Measures) int {
	lh := 2 * (m.l + m.h)
	lw := 2 * (m.l + m.w)
	hw := 2 * (m.h + m.w)
	return min(lh, lw, hw) + (m.l * m.w * m.h)
}

func CalcSquareFeetWrapPaperWithSlack(m Measures) int {
	smallest := m.l * m.w
	if smallest > m.l*m.h {
		smallest = m.l * m.h
	}
	if smallest > m.w*m.h {
		smallest = m.w * m.h
	}
	return (2 * (m.l * m.w)) + (2 * (m.w * m.h)) + (2 * (m.h * m.l)) + smallest
}
