# Advent of Code 2026

Solutions in Go, Java and OCaml. All three share the inputs in [`inputs/`](inputs):

- `inputs/dayNN.txt`: the real puzzle input
- `inputs/dayNN_test.txt`: optional example input. When it exists, it runs before the real input.

When no day is given, every runner picks the current AoC day. Puzzles unlock at midnight EST, and the
edition has 12 days (`LastDay` / `LAST_DAY` / `last_day` if that changes).

To download inputs, set `AOC_SESSION` to your adventofcode.com session cookie.

## Go (`go/`)

Write solutions in `puzzle/solvers/dayNN/solver.go`. To run several solvers for one day, add them in `solvermap.go`.

```sh
cd go
go run .                    # current day
go run . 3                  # day 3 (same as -d 3)
go run . --download         # download today's input, then solve
go run . 3 --submit 1       # solve day 3 and submit part 1
go run . -l                 # leaderboard for the day (needs AOC_LEADERBOARD_ID)
go run . stats              # global completion stats for the year
```

## Java (`java/`)

Write solutions in `src/main/java/com/asantosdev/solutions/DayNN.java`. Each class is found by its name.

```sh
cd java
./gradlew run -q                              # current day
./gradlew run -q --args="3"                   # day 3
./gradlew run -q --args="3 --download"        # download day 3's input, then solve
./gradlew spotlessApply                       # format the code
```

## OCaml (`ocaml/`)

Write solutions in `lib/solutions/dayNN.ml` (`parse`, `part1`, `part2`). The days are listed in `lib/registry.ml`.

```sh
cd ocaml
dune exec aoc                  # current day
dune exec aoc -- 3             # day 3
dune exec aoc -- 3 --download  # download day 3's input (uses curl), then solve
dune fmt                       # format the code
```
