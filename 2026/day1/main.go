package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path"
	"strconv"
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

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	ids := make(map[string]uint)

	for scanner.Scan() {
		line := scanner.Text()
		if _, exists := ids[line]; !exists {
			ids[line] = 0
		}
		ids[line]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var top uint
	var bot uint = math.MaxUint
	grouped := make(map[uint][]string)
	for id, dup := range ids {
		if dup > top {
			top = dup
		}
		if dup < bot {
			bot = dup
		}
		if _, exists := grouped[dup]; !exists {
			grouped[dup] = make([]string, 0)
		}
		grouped[dup] = append(grouped[dup], id)
	}

	var rep1 uint = 1
	var res1 uint64 = 1

loop1:
	for {
		for _, idRaw := range grouped[top] {
			id, err := strconv.ParseUint(idRaw, 10, 64)
			if err != nil {
				log.Fatal(err)
			}
			res1 *= id
			if rep1 >= 3 {
				break loop1
			}
			rep1++
		}
		top--
	}

	var rep2 uint = 1
	var res2 uint64 = 1

loop2:
	for {
		for _, idRaw := range grouped[bot] {
			id, err := strconv.ParseUint(idRaw, 10, 64)
			if err != nil {
				log.Fatal(err)
			}
			res2 *= id
			if rep2 >= 3 {
				break loop2
			}
			rep2++
		}
		bot++
	}

	fmt.Println(res1, res2)
}
