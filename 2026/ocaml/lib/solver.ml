(** A solver for one day of Advent of Code.

    [parse] turns the raw contents of the input file into whatever
    representation is convenient for the day, which is then given to both parts.
*)
module type S = sig
  type input

  val parse : string -> input
  val part1 : input -> string
  val part2 : input -> string
end
