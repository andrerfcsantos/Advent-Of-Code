package main

import (
	"fmt"

	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day01"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day02"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day03"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day04"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day05"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day06"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day07"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day08"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day09"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day10"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day11"
	"github.com/andrerfcsantos/Advent-Of-Code/2026/go/puzzle/solvers/day12"
)

func GetSolversForDay(year int, day int) ([]puzzle.Solver, error) {
	var yearSolvers map[int][]func() puzzle.Solver
	var solverFactories []func() puzzle.Solver
	var ok bool

	if yearSolvers, ok = solverMap[year]; !ok {
		return nil, fmt.Errorf("there is no solver for the year %v", year)
	}

	if solverFactories, ok = yearSolvers[day]; !ok {
		return nil, fmt.Errorf("there is no solver for the day %v of %v", day, year)
	}

	// Create new solver instances from factories
	solvers := make([]puzzle.Solver, len(solverFactories))
	for i, factory := range solverFactories {
		solvers[i] = factory()
	}

	return solvers, nil
}

// solverMap maps year -> day -> solver factories. Add more factories to a day
// to run (and compare) several solvers for the same puzzle.
var solverMap = map[int]map[int][]func() puzzle.Solver{
	2026: {
		1: {
			func() puzzle.Solver { return day01.NewSolver() },
		},
		2: {
			func() puzzle.Solver { return day02.NewSolver() },
		},
		3: {
			func() puzzle.Solver { return day03.NewSolver() },
		},
		4: {
			func() puzzle.Solver { return day04.NewSolver() },
		},
		5: {
			func() puzzle.Solver { return day05.NewSolver() },
		},
		6: {
			func() puzzle.Solver { return day06.NewSolver() },
		},
		7: {
			func() puzzle.Solver { return day07.NewSolver() },
		},
		8: {
			func() puzzle.Solver { return day08.NewSolver() },
		},
		9: {
			func() puzzle.Solver { return day09.NewSolver() },
		},
		10: {
			func() puzzle.Solver { return day10.NewSolver() },
		},
		11: {
			func() puzzle.Solver { return day11.NewSolver() },
		},
		12: {
			func() puzzle.Solver { return day12.NewSolver() },
		},
	},
}
