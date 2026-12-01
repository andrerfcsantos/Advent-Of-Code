open Aoc

let year = 2026

(** Last puzzle day of the edition (AoC has 12 days since 2025). *)
let last_day = 12

(** 2026-12-01 00:00:00 EST (UTC-5), when the first puzzle unlocks. *)
let start_epoch = 1796101200.

(** Day of the most recently unlocked puzzle. Returns 1 before the event starts
    and [last_day] after it ends. *)
let current_day () =
  let elapsed = Unix.gettimeofday () -. start_epoch in
  if elapsed < 0. then 1 else min last_day (int_of_float (elapsed /. 86400.) + 1)

let format_time ns =
  if ns < 1e3 then Printf.sprintf "%.0fns" ns
  else if ns < 1e6 then Printf.sprintf "%.2fµs" (ns /. 1e3)
  else if ns < 1e9 then Printf.sprintf "%.2fms" (ns /. 1e6)
  else Printf.sprintf "%.3fs" (ns /. 1e9)

let time = Clock.time

let run day (module S : Solver.S) input_file =
  let raw, reading = time (fun () -> Utils.read_file input_file) in
  let input, processing = time (fun () -> S.parse raw) in
  let p1, t1 = time (fun () -> S.part1 input) in
  let p2, t2 = time (fun () -> S.part2 input) in
  let sep = String.concat "" (List.init 21 (fun _ -> "🎅")) in
  print_endline sep;
  Printf.printf "🎄 Day %02d | Input file: %s\n" day input_file;
  Printf.printf "🎄 Input: reading=%s | processing=%s\n" (format_time reading)
    (format_time processing);
  Printf.printf "🎄 Part 1: %s (in %s)\n" p1 (format_time t1);
  Printf.printf "🎄 Part 2: %s (in %s)\n" p2 (format_time t2);
  print_endline sep

let download ~session day target =
  if session = "" then
    failwith
      "A session is needed to download inputs: set AOC_SESSION or pass \
       --session";
  let url =
    Printf.sprintf "https://adventofcode.com/%d/day/%d/input" year day
  in
  let cmd =
    Filename.quote_command "curl"
      [ "-sSf"; "-H"; "Cookie: session=" ^ session; "-o"; target; url ]
  in
  if Sys.command cmd <> 0 then failwith "Downloading the input with curl failed"

let () =
  let day = ref None in
  let input_dir = ref "../inputs" in
  let do_download = ref false in
  let session = ref (Option.value (Sys.getenv_opt "AOC_SESSION") ~default:"") in
  let set_day d = day := Some d in
  let specs =
    [
      ("-d", Arg.Int set_day, "DAY Day to run (same as the positional argument)");
      ( "-i",
        Arg.Set_string input_dir,
        "DIR Directory with the input files (default ../inputs)" );
      ("--input-dir", Arg.Set_string input_dir, "DIR Same as -i");
      ( "--download",
        Arg.Set do_download,
        " Download the day's input before running (uses curl)" );
      ( "--session",
        Arg.Set_string session,
        "TOKEN AoC session cookie (default: AOC_SESSION env)" );
    ]
  in
  let anon s =
    match int_of_string_opt s with
    | Some d -> set_day d
    | None -> raise (Arg.Bad ("not a day number: " ^ s))
  in
  Arg.parse (Arg.align specs) anon
    (Printf.sprintf
       "Advent of Code %d.\n\
        Usage: aoc [DAY] [options]\n\
        DAY defaults to the current AoC day.\n"
       year);
  let day = Option.value !day ~default:(current_day ()) in
  if day < 1 || day > last_day then (
    Printf.eprintf "Invalid day %d: must be between 1 and %d\n" day last_day;
    exit 1);
  let file suffix =
    Filename.concat !input_dir (Printf.sprintf "day%02d%s.txt" day suffix)
  in
  let input_file = file "" and test_file = file "_test" in
  if !do_download then download ~session:!session day input_file;
  if not (Sys.file_exists input_file) then (
    Printf.eprintf
      "Input file %s not found. Download it with --download or place it there \
       manually.\n"
      input_file;
    exit 1);
  match Registry.find day with
  | None ->
      Printf.eprintf "No solver registered for day %d\n" day;
      exit 1
  | Some solver ->
      if Sys.file_exists test_file then run day solver test_file;
      run day solver input_file
