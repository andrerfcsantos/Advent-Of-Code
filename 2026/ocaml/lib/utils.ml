(** Helpers for reading and parsing puzzle inputs. *)

let read_file path = In_channel.with_open_bin path In_channel.input_all

(** All lines of the input, with trailing ['\r'] removed. *)
let lines s =
  String.split_on_char '\n' s
  |> List.map (fun l ->
      if String.ends_with ~suffix:"\r" l then
        String.sub l 0 (String.length l - 1)
      else l)

(** Lines of the input, trimmed, skipping blank ones. *)
let non_empty_lines s =
  lines s |> List.map String.trim |> List.filter (fun l -> l <> "")

(** Groups of lines separated by blank lines. *)
let grouped_lines s =
  let flush acc groups = if acc = [] then groups else List.rev acc :: groups in
  let rec go acc groups = function
    | [] -> List.rev (flush acc groups)
    | l :: rest ->
        if String.trim l = "" then go [] (flush acc groups) rest
        else go (l :: acc) groups rest
  in
  go [] [] (lines s)

(** Every (possibly negative) integer that appears in a string. *)
let ints s =
  let re = Str.regexp "-?[0-9]+" in
  let rec go pos acc =
    match Str.search_forward re s pos with
    | exception Not_found -> List.rev acc
    | _ ->
        let m = Str.matched_string s in
        go (Str.match_end ()) (int_of_string m :: acc)
  in
  go 0 []

(** The input as a grid of characters, one row per non-empty line. *)
let grid s =
  non_empty_lines s
  |> List.map (fun l -> Array.init (String.length l) (String.get l))
  |> Array.of_list
