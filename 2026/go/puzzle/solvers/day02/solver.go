package day02

import (
	"slices"
	"strconv"

	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/utils"
)

const WaypointPattern = "roygbv"
const StartingColor = 'r'

type Color rune

type Move struct {
	From Color
	To   Color
}

type Solver struct {
	program []rune
	dists   map[Move]int
	freqs   map[rune]int
}

func NewSolver() *Solver {
	return &Solver{
		dists: map[Move]int{},
	}
}

func (s *Solver) ProcessInput(input string) error {
	s.program = utils.StringRunes(input)
	s.dists = s.precomputeMoveDistances()
	s.freqs = s.precomputeProgramFrequency(s.program)
	return nil
}

func (s *Solver) getDist(a, b rune) int {
	dist, ok := s.dists[Move{From: Color(a), To: Color(b)}]
	if !ok {
		return -1
	}
	return dist
}

func (s *Solver) precomputeMoveDistances() map[Move]int {
	patternRunes := utils.StringRunes(WaypointPattern)

	dists := map[Move]int{}
	for _, r := range patternRunes {
		dists[Move{
			From: Color(r),
			To:   Color(r),
		}] = len(patternRunes)
	}

	for i := 0; i < len(patternRunes)-1; i++ {
		for j := i + 1; j < len(patternRunes); j++ {
			dists[Move{
				From: Color(patternRunes[i]),
				To:   Color(patternRunes[j]),
			}] = j - i

			dists[Move{
				From: Color(patternRunes[j]),
				To:   Color(patternRunes[i]),
			}] = len(patternRunes) - j + i

		}
	}

	return dists
}

func (s *Solver) precomputeProgramFrequency(program []rune) map[rune]int {
	freqs := map[rune]int{}

	for _, r := range program {
		freqs[r] += 1
	}

	return freqs
}

func (s *Solver) Part1() (string, error) {
	start := 'r'
	currentColor := start

	traveled := 0
	for i := 0; i < len(s.program); i++ {
		to := s.program[i]
		traveled += s.getDist(currentColor, to)
		currentColor = to
	}

	return strconv.Itoa(traveled), nil
}

func (s *Solver) Part2() (string, error) {
	patternRunes := utils.StringRunes(WaypointPattern)
	si := slices.Index(patternRunes, StartingColor)

	lookupOrder := make([]rune, 0, len(patternRunes))

	for n := range patternRunes {
		_, i := utils.EuclideanDivMod(si-n, len(patternRunes))
		lookupOrder = append(lookupOrder, patternRunes[i])
	}

	currentColor := StartingColor
	totalDist := 0
	for _, c := range lookupOrder {
		moveDist := s.getDist(currentColor, c)
		totalDist += moveDist + (len(patternRunes) * (s.freqs[c] - 1))
		currentColor = c
	}

	return strconv.Itoa(totalDist), nil
}
