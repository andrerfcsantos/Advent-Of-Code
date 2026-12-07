package day03

import (
	"errors"
	"strconv"

	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/utils"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/utils/geometry"
)

type Solver struct {
	trees       map[geometry.Point2D]any
	forestXSize int
	forestYSize int
}

func NewSolver() *Solver {
	return &Solver{
		trees: make(map[geometry.Point2D]any),
	}
}

func (s *Solver) ProcessInput(input string) error {
	lines := utils.TrimmedLinesNoEmpty(input)
	if len(lines) == 0 {
		return errors.New("no lines found")
	}
	s.forestYSize = len(lines)
	s.forestXSize = len(utils.StringRunes(lines[0]))

	for i, l := range lines {
		for j, r := range l {
			if r == '#' {
				s.trees[geometry.Point2D{X: i, Y: j}] = struct{}{}
			}
		}
	}

	return nil
}

func (s *Solver) isInbounds(pt geometry.Point2D) bool {
	return pt.X >= 0 && pt.Y >= 0 && pt.X < s.forestXSize && pt.Y < s.forestYSize
}

func (s *Solver) isTopLeftOfSquare(tl geometry.Point2D, rotation geometry.Vector2D) bool {

	r1 := rotation.CrossProduct()
	r2 := r1.CrossProduct()

	if !s.isInbounds(tl) {
		return false
	}
	tr := tl.Add(rotation)
	if !s.isInbounds(tr) {
		return false
	}
	bl := tr.Add(r1)
	if !s.isInbounds(bl) {
		return false
	}
	br := bl.Add(r2)
	if !s.isInbounds(br) {
		return false
	}

	for _, p := range []geometry.Point2D{tl, tr, bl, br} {
		if _, ok := s.trees[p]; !ok {
			return false
		}
	}
	return true
}

func (s *Solver) Part1() (string, error) {
	squares := 0
	for tl := range s.trees {
		maxSquareSize := min(s.forestXSize-tl.X-1, s.forestYSize-tl.Y-1)

		for i := 1; i <= maxSquareSize; i++ {
			if s.isTopLeftOfSquare(tl, geometry.Vector2D{DX: i, DY: 0}) {
				squares += 1
			}
		}
	}
	return strconv.Itoa(squares), nil
}

func (s *Solver) Part2() (string, error) {

	squares := 0
	for tl := range s.trees {
		for dx := 1; dx < (s.forestXSize - tl.X); dx++ {
			for dy := 0; dy < (s.forestYSize - tl.Y); dy++ {
				if s.isTopLeftOfSquare(tl, geometry.Vector2D{DX: dx, DY: dy}) {
					squares += 1
				}
			}
		}
	}

	return strconv.Itoa(squares), nil
}
