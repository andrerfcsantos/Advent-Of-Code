package com.asantosdev.solutions;

/**
 * A solver for one day of Advent of Code. A fresh instance is created for every input file, so
 * state parsed in {@link #processInput(String)} can be kept in fields and shared by both parts.
 */
public interface Solver {
  void processInput(String input);

  String part1();

  String part2();
}
