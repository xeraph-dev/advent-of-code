package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
)

type Button interface {
	Eval(digits string) string
	String() string
}

type ButtonNoop struct{}
type ButtonNumber struct{ value string }
type ButtonMult struct{ value string }
type ButtonDiv struct{ value string }
type ButtonMap struct {
	from string
	to   string
}
type ButtonOct struct{}
type ButtonBksp struct{}

func (ButtonNoop) Eval(digits string) string       { return digits }
func (btn ButtonNumber) Eval(digits string) string { return digits + btn.value }
func (btn ButtonMult) Eval(digits string) string {
	if digits == "" {
		return ""
	}
	num, err := strconv.Atoi(digits)
	if err != nil {
		log.Fatal(err)
	}
	val, err := strconv.Atoi(btn.value)
	if err != nil {
		log.Fatal(err)
	}

	return strconv.Itoa(num * val)
}
func (btn ButtonDiv) Eval(digits string) string {
	if digits == "" {
		return ""
	}
	num, err := strconv.Atoi(digits)
	if err != nil {
		log.Fatal(err)
	}
	val, err := strconv.Atoi(btn.value)
	if err != nil {
		log.Fatal(err)
	}

	return strconv.Itoa(num / val)
}
func (btn ButtonMap) Eval(digits string) string {
	if btn.from == "0" && digits == "" {
		return btn.to
	}
	return strings.ReplaceAll(digits, btn.from, btn.to)
}
func (btn ButtonOct) Eval(digits string) string {
	if digits == "" {
		return ""
	}
	num, err := strconv.Atoi(digits)
	if err != nil {
		log.Fatal(err)
	}

	return strconv.FormatInt(int64(num), 8)
}
func (btn ButtonBksp) Eval(digits string) string {
	if digits == "" {
		return digits
	}
	return digits[:len(digits)-1]
}

func (btn ButtonNoop) String() string   { return "[]" }
func (btn ButtonNumber) String() string { return "[" + btn.value + "]" }
func (btn ButtonMult) String() string   { return "[*" + btn.value + "]" }
func (btn ButtonDiv) String() string    { return "[/" + btn.value + "]" }
func (btn ButtonMap) String() string    { return "[" + btn.from + "->" + btn.to + "]" }
func (btn ButtonOct) String() string    { return "[oct]" }
func (btn ButtonBksp) String() string   { return "[bksp]" }

func ButtonFromString(raw string) Button {
	raw = raw[1 : len(raw)-1]
	switch {
	case raw == "oct":
		return ButtonOct{}
	case raw == "bksp":
		return ButtonBksp{}
	case strings.HasPrefix(raw, "*"):
		return ButtonMult{value: strings.TrimPrefix(raw, "*")}
	case strings.HasPrefix(raw, "/"):
		return ButtonDiv{value: strings.TrimPrefix(raw, "/")}
	case strings.Contains(raw, "->"):
		parts := strings.Split(raw, "->")
		return ButtonMap{from: parts[0], to: parts[1]}
	default:
		return ButtonNumber{value: raw}
	}
}

type Buttons []Button

func (btns Buttons) Eval(limit int) int {
	digits := ""
	for _, btn := range btns {
		next := btn.Eval(digits)
		if limit > 0 && len(next) > limit {
			continue
		}
		digits = next
	}
	if digits == "" {
		return 0
	}
	num, err := strconv.Atoi(digits)
	if err != nil {
		log.Fatal(err)
	}
	return num
}

func (btns Buttons) String() string {
	str := strings.Builder{}
	for _, btn := range btns {
		if _, ok := btn.(ButtonNoop); !ok {
			str.WriteString(btn.String())
		}
	}
	return str.String()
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
	s.Split(bufio.ScanWords)

	allButtons := make([]Button, 0)

	for s.Scan() {
		allButtons = append(allButtons, ButtonFromString(s.Text()))
	}

	if err := s.Err(); err != nil {
		log.Fatal(err)
	}

	sum := 0
	seen := map[int]bool{0: true}

	current := []Buttons{{}}

	ok := true

	for ok {
		var next []Buttons

		ok = false

		for _, buttons := range current {
			for _, btn := range allButtons {
				ns := append(slices.Clone(buttons), btn)
				res := ns.Eval(4)

				if !seen[res] {
					ok = true
					seen[res] = true
					sum += res
					next = append(next, ns)
				}

			}
		}

		current = next
	}

	for _, btn := range current {
		fmt.Println(btn)
	}

	fmt.Println(sum)
}
