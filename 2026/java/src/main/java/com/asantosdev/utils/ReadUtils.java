package com.asantosdev.utils;

import java.util.List;
import java.util.stream.Stream;

public final class ReadUtils {

  private ReadUtils() {}

  /** Lines of the input, skipping blank ones. */
  public static List<String> nonEmptyLines(String input) {
    return input.lines().filter(line -> !line.isBlank()).toList();
  }

  /** Splits the input into groups separated by blank lines; each group is a list of lines. */
  public static List<List<String>> groupedLines(String input) {
    return Stream.of(input.split("\\R\\s*\\R"))
        .filter(group -> !group.isBlank())
        .map(group -> group.lines().toList())
        .toList();
  }

  /** Input as a grid of characters, one row per non-empty line. */
  public static char[][] grid(String input) {
    return nonEmptyLines(input).stream().map(String::toCharArray).toArray(char[][]::new);
  }
}
