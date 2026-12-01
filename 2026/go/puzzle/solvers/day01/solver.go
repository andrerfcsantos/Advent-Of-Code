package day01

import (
	"slices"
	"strconv"

	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/utils"
)

type Solver struct {
	ids   []int
	freqs []IdFreq
}

type IdFreq struct {
	id   int
	freq int
}

func NewSolver() *Solver {
	return &Solver{ids: make([]int, 0), freqs: make([]IdFreq, 0)}
}

func (s *Solver) ProcessInput(input string) error {
	lines := utils.TrimmedLinesNoEmpty(input)

	for _, line := range lines {
		s.ids = append(s.ids, utils.MustAtoi(line))
	}

	return nil
}

func (s *Solver) Part1() (string, error) {
	freqMap := map[int]int{}

	for _, id := range s.ids {
		freqMap[id]++
	}

	for id, freq := range freqMap {
		s.freqs = append(s.freqs, IdFreq{id: id, freq: freq})
	}

	slices.SortFunc(s.freqs, func(a, b IdFreq) int {
		return b.freq - a.freq
	})

	n := 3
	topIds := make([]int, 0, n)
	for i := range n {
		topIds = append(topIds, s.freqs[i].id)
	}

	acc := 1
	for _, id := range topIds {
		acc *= id
	}

	return strconv.Itoa(acc), nil
}

func (s *Solver) Part2() (string, error) {
	n := 3
	lowerIds := make([]int, 0, n)
	for i := range n {
		lowerIds = append(lowerIds, s.freqs[len(s.freqs)-i-1].id)
	}

	acc := 1
	for _, id := range lowerIds {
		acc *= id
	}

	return strconv.Itoa(acc), nil
}
