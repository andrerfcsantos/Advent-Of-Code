(** Day number -> solver. *)
let solvers : (int * (module Solver.S)) list =
  [
    (1, (module Day01));
    (2, (module Day02));
    (3, (module Day03));
    (4, (module Day04));
    (5, (module Day05));
    (6, (module Day06));
    (7, (module Day07));
    (8, (module Day08));
    (9, (module Day09));
    (10, (module Day10));
    (11, (module Day11));
    (12, (module Day12));
  ]

let find day = List.assoc_opt day solvers
