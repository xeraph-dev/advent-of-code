package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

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

	forest := make([][]bool, 0)

	for s.Scan() {
		line := s.Text()
		ls := bufio.NewScanner(strings.NewReader(line))
		ls.Split(bufio.ScanRunes)

		forestLine := make([]bool, 0)

		for ls.Scan() {
			ch, _ := utf8.DecodeRuneInString(ls.Text())
			if unicode.IsSpace(ch) {
				continue
			}

			switch ch {
			case '#':
				forestLine = append(forestLine, true)
			case '.':
				forestLine = append(forestLine, false)
			default:
				log.Fatalf("unexpected character: %c", ch)
			}
		}

		if err := ls.Err(); err != nil {
			log.Fatal(err)
		}

		forest = append(forest, forestLine)
	}

	if err := s.Err(); err != nil {
		log.Fatal(err)
	}

	squares := 0

	for row := 0; row < len(forest); row++ {
		for col := 0; col < len(forest[row]); col++ {
			if forest[row][col] {
				for i := 1; row+i < len(forest) && col+i < len(forest[row]); i++ {
					for j := 0; row+j < len(forest) && row+j+i < len(forest) && col+i-j >= 0 && col+i-j < len(forest) && col-j >= 0 && col-j < len(forest); j++ {
						if forest[row+j][col+i] && forest[row+j+i][col+i-j] && forest[row+i][col-j] {
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Println(squares)
}
