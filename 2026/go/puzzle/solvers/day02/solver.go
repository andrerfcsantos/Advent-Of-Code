package day02

import (
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/utils"
)

type Solver struct {
	lines []string
}

func NewSolver() *Solver {
	return &Solver{}
}

func (s *Solver) ProcessInput(input string) error {
	s.lines = utils.TrimmedLinesNoEmpty(input)
	return nil
}

func (s *Solver) Part1() (string, error) {
	return "", nil
}

func (s *Solver) Part2() (string, error) {
	return "", nil
}
