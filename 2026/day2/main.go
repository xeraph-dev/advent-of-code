package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"unicode"
	"unicode/utf8"
)

type WayPoint struct {
	code rune
	next *WayPoint
}

func NewWayPoint(code rune) *WayPoint {
	return &WayPoint{code: code}
}

func (wp *WayPoint) Add(code rune) *WayPoint {
	nwp := &WayPoint{code: code}
	wp.next = nwp
	return nwp
}

func (wp *WayPoint) Finish(code rune, fwp *WayPoint) *WayPoint {
	nwp := wp.Add(code)
	nwp.next = fwp
	return nwp
}

func (wp *WayPoint) Distance(other *WayPoint) int {
	res := 1
	curr := wp.next
	for curr != other {
		res++
		curr = curr.next
	}

	return res
}

type Instructions struct {
	first *Instruction
	last  *Instruction
}

func NewInstructions(wp *WayPoint) *Instructions {
	instr := NewInstruction(wp)
	return &Instructions{first: instr, last: instr}
}

func (instr *Instructions) DistanceTraveled() (res int) {
	curr := instr.first
	for curr != nil {
		if curr.next != nil {
			res += curr.wp.Distance(curr.next.wp)
		}

		curr = curr.next
	}
	return
}

func (instr *Instructions) MaxDistanceTraveled() (res int) {
	curr := instr.first
	for curr != nil {
		if curr.next != nil {
			curr.next.Swap(curr.FurthestInstruction())
			res += curr.wp.Distance(curr.next.wp)
		}

		curr = curr.next
	}
	return
}

func (instr *Instructions) Add(wp *WayPoint) {
	instr.last.next = NewInstruction(wp)
	instr.last.next.prev = instr.last
	instr.last = instr.last.next
}

type Instruction struct {
	wp   *WayPoint
	prev *Instruction
	next *Instruction
}

func NewInstruction(wp *WayPoint) *Instruction {
	return &Instruction{wp: wp}
}

func (instr *Instruction) FurthestInstruction() (top *Instruction) {
	curr := instr
	maxD := 0
	for curr != nil {
		if curr.next != nil {
			d := instr.wp.Distance(curr.next.wp)
			if d > maxD {
				top = curr.next
				maxD = d
			}
		}

		curr = curr.next
	}
	return
}

func (instr *Instruction) Swap(other *Instruction) {
	if instr == other {
		return
	}

	iPrev, iNext := instr.prev, instr.next
	oPrev, oNext := other.prev, other.next

	if iPrev != nil {
		iPrev.next = other
	}
	if iNext != nil {
		iNext.prev = other
	}
	if oPrev != nil {
		oPrev.next = instr
	}
	if oNext != nil {
		oNext.prev = instr
	}

	instr.prev, instr.next = oPrev, oNext
	other.prev, other.next = iPrev, iNext

	if iNext == other {
		instr.prev = other
		other.next = instr
	} else if oNext == instr {
		other.prev = instr
		instr.next = other
	}
}

func main() {
	wps := make(map[rune]*WayPoint)
	wps['r'] = NewWayPoint('r')
	wps['o'] = wps['r'].Add('o')
	wps['y'] = wps['o'].Add('y')
	wps['g'] = wps['y'].Add('g')
	wps['b'] = wps['g'].Add('b')
	wps['v'] = wps['b'].Finish('v', wps['r'])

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
	scanner.Split(bufio.ScanRunes)

	instr := NewInstructions(wps['r'])

	for scanner.Scan() {
		r, _ := utf8.DecodeRuneInString(scanner.Text())
		if !unicode.IsSpace(r) {
			instr.Add(wps[r])
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(instr.DistanceTraveled(), instr.MaxDistanceTraveled())
}
