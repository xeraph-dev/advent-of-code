package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"slices"
)

func minInstructions(code []rune, colors []rune) (instructions int) {
	pattern := slices.Clone(code[:len(colors)])

loop:
	for i := range pattern {
		for j := i; j < len(code); j += len(pattern) {
			if code[j] != '?' {
				if pattern[i] != '?' {
					if code[j] != pattern[i] {
						pattern = slices.Clone(code[:len(pattern)+1])
						goto loop
					}
				} else {
					pattern[i] = code[j]
				}
			}
		}
	}

	if len(pattern) == 0 {
		instructions++
	} else {
		instructions += len(pattern)
	}

	return
}

func main() {
	pwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	var input string
	flag.StringVar(&input, "input", path.Join(pwd, "input.txt"), "input file")

	flag.Parse()

	file, err := os.Open(input)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	s := bufio.NewScanner(file)
	s.Split(bufio.ScanLines)

	var instructions int

	giant := make([]rune, 0)
	allColors := make([]rune, 0)

	for s.Scan() {
		line := []rune(s.Text())
		giant = append(giant, line...)

		colors := make([]rune, 0)
		for _, ch := range line {
			if ch != '?' && !slices.Contains(colors, ch) {
				colors = append(colors, ch)
				if !slices.Contains(allColors, ch) {
					allColors = append(allColors, ch)
				}
			}
		}
		instructions += minInstructions(line, colors)
	}

	if err := s.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(instructions, minInstructions(giant, allColors))
}
