external now_ns : unit -> float = "aoc_clock_ns"
(** Monotonic clock with nanosecond resolution (as a float). *)

(** Runs [f] and returns its result together with the elapsed time in
    nanoseconds. *)
let time f =
  let t0 = now_ns () in
  let r = f () in
  (r, now_ns () -. t0)
