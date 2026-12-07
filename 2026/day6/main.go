package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path"
	"slices"
	"strings"
)

func sign(x int) int {
	if x == 0 {
		return 0
	} else if x > 0 {
		return 1
	} else {
		return -1
	}
}

func getMVec(matrix [][]string) [2]int {
	var mCoord1 [2]int
	var mCoord2 [2]int
	var mCoord3 [2]int

	for i, row := range matrix {
		for j, id := range row {
			switch id {
			case "1":
				mCoord1[0] = i
				mCoord1[1] = j
			case "2":
				mCoord2[0] = i
				mCoord2[1] = j
			case "3":
				mCoord3[0] = i
				mCoord3[1] = j
			}
		}
	}

	return [2]int{mCoord2[0] - mCoord1[0], mCoord2[1] - mCoord1[1]}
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

	nodes := make(map[string][]string)

	for s.Scan() {
		parts := strings.Split(s.Text(), "-")
		id := parts[0]
		conn := strings.Split(parts[1], ",")

		nodes[id] = append(nodes[id], conn...)

		for _, edge := range conn {
			nodes[edge] = append(nodes[edge], id)
		}
	}

	var edge string
	for id, edges := range nodes {
		if len(edges) == 2 {
			edge = id
			break
		}
	}

	border := []string{edge}

loop:
	for {
		for _, nextEdge := range nodes[edge] {
			if len(nodes[nextEdge]) <= 3 && !slices.Contains(border, nextEdge) {
				edge = nextEdge
				border = append(border, nextEdge)
				switch len(nodes[nextEdge]) {
				case 2:
					break loop
				case 3:
					continue loop
				}
			}
		}

		if len(nodes[edge]) == 2 {
			break
		}
	}

	size := len(border)
	matrix := make([][]string, size)
	for i := range matrix {
		matrix[i] = make([]string, size)
	}
	matrix[0][0] = border[0]

	for i := range size - 1 {
		for j := range i + 1 {
			rightEdge := slices.IndexFunc(nodes[matrix[j][i]], func(edge string) bool {
				inMatrix := !slices.ContainsFunc(matrix, func(row []string) bool {
					return slices.Contains(row, edge)
				})
				if j-1 >= 0 {
					return inMatrix && slices.Contains(nodes[matrix[j-1][i+1]], edge)
				} else {
					return inMatrix
				}
			})
			matrix[j][i+1] = nodes[matrix[j][i]][rightEdge]

			leftEdge := slices.IndexFunc(nodes[matrix[i][j]], func(edge string) bool {
				inMatrix := !slices.ContainsFunc(matrix, func(row []string) bool {
					return slices.Contains(row, edge)
				})
				if j-1 >= 0 {
					return inMatrix && slices.Contains(nodes[matrix[i+1][j-1]], edge)
				} else {
					return inMatrix
				}
			})
			matrix[i+1][j] = nodes[matrix[i][j]][leftEdge]

			for _, e1 := range nodes[matrix[j][i+1]] {
				for _, e2 := range nodes[matrix[i+1][j]] {
					if e1 == e2 && !slices.ContainsFunc(matrix, func(row []string) bool { return slices.Contains(row, e1) }) {
						matrix[i+1][j+1] = e1
					}
				}
			}
		}
	}

	coord1 := [2]int{47, 30}
	coord2 := [2]int{29, 59}

	vec := [2]int{coord2[0] - coord1[0], coord2[1] - coord1[1]}
	mVec := getMVec(matrix)

	if math.Abs(float64(vec[0])) != math.Abs(float64(mVec[0])) && math.Abs(float64(vec[1])) != math.Abs(float64(mVec[1])) {
		for row := range matrix {
			for col := row + 1; col < len(matrix[row]); col++ {
				matrix[row][col], matrix[col][row] = matrix[col][row], matrix[row][col]
			}
		}
	}

	if sign(vec[0]) != sign(mVec[0]) {
		for i := 0; i < len(matrix)/2; i++ {
			matrix[i], matrix[len(matrix)-1-i] = matrix[len(matrix)-1-i], matrix[i]
		}
	}

	if sign(vec[1]) != sign(mVec[1]) {
		for i := range matrix {
			for j := 0; j < len(matrix[i])/2; j++ {
				matrix[i][j], matrix[i][len(matrix[i])-1-j] = matrix[i][len(matrix[i])-1-j], matrix[i][j]
			}
		}
	}

	for row := range matrix {
		for col := range matrix[row] {
			if matrix[row][col] == "2026" {
				fmt.Println("2026", row+20, col+26)
			}
		}
	}
	fmt.Println(matrix[size/2][size/2])

	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
}
