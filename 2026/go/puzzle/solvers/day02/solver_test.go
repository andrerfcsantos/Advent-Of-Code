package day02

import (
	"testing"
)

type TestCase struct {
	Program          string
	DistanceExpected string
}

func TestExamplesPart1(t *testing.T) {
	tests := []TestCase{
		{Program: "obbvb", DistanceExpected: "16"},
		{Program: "roygbv", DistanceExpected: "11"},
		{Program: "vbgyor", DistanceExpected: "30"},
		{Program: "vvvvvv", DistanceExpected: "35"},
	}

	for _, test := range tests {
		s := NewSolver()
		err := s.ProcessInput(test.Program)
		if err != nil {
			t.Error(err)
		}

		res, err := s.Part1()
		if err != nil {
			t.Error(err)
		}
		if res != test.DistanceExpected {
			t.Errorf("Program %s, expected %s, got %s", test.Program, test.DistanceExpected, res)
		}
	}
}
