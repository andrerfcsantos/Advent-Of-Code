package com.asantosdev;

import com.asantosdev.solutions.Solver;
import com.asantosdev.utils.Inputs;
import com.asantosdev.utils.Solvers;
import com.google.common.base.Stopwatch;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.util.concurrent.Callable;
import picocli.CommandLine;
import picocli.CommandLine.Command;
import picocli.CommandLine.Option;
import picocli.CommandLine.Parameters;

@Command(
    name = "aoc",
    mixinStandardHelpOptions = true,
    description = "Runs the Advent of Code " + AdventOfCode.YEAR + " solutions.")
public class AdventOfCode implements Callable<Integer> {

  public static final int YEAR = 2026;

  /** Last puzzle day of the edition (AoC has 12 days since 2025). */
  public static final int LAST_DAY = 12;

  @Parameters(
      index = "0",
      arity = "0..1",
      description = "Day to run (1-12). Defaults to the current AoC day.")
  private Integer day;

  @Option(
      names = {"-i", "--input-dir"},
      description = "Directory with the input files. Default: ${DEFAULT-VALUE}",
      defaultValue = "../inputs")
  private Path inputDir;

  @Option(
      names = {"--download"},
      description = "Download the day's input before running (needs AOC_SESSION or --session).")
  private boolean download;

  @Option(
      names = {"-s", "--session"},
      description = "AoC session cookie. Defaults to the AOC_SESSION env variable.",
      defaultValue = "${env:AOC_SESSION}")
  private String session;

  @Override
  public Integer call() throws Exception {
    int d = day != null ? day : currentDay();
    if (d < 1 || d > LAST_DAY) {
      System.err.printf("Invalid day %d: must be between 1 and %d%n", d, LAST_DAY);
      return 1;
    }

    Path inputFile = inputDir.resolve(String.format("day%02d.txt", d));
    Path testFile = inputDir.resolve(String.format("day%02d_test.txt", d));

    if (download) {
      Inputs.download(session, YEAR, d, inputFile);
    }

    if (!Files.exists(inputFile)) {
      System.err.printf(
          "Input file %s not found. Download it with --download or place it there manually.%n",
          inputFile);
      return 1;
    }

    if (Files.exists(testFile)) {
      run(d, testFile);
    }
    run(d, inputFile);
    return 0;
  }

  private static void run(int day, Path inputFile) throws Exception {
    Solver solver = Solvers.forDay(day);

    Stopwatch stopwatch = Stopwatch.createStarted();
    String input = Files.readString(inputFile);
    Duration reading = stopwatch.elapsed();

    stopwatch.reset().start();
    solver.processInput(input);
    Duration processing = stopwatch.elapsed();

    stopwatch.reset().start();
    String part1 = solver.part1();
    Duration part1Time = stopwatch.elapsed();

    stopwatch.reset().start();
    String part2 = solver.part2();
    Duration part2Time = stopwatch.elapsed();

    System.out.println("🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅");
    System.out.printf("🎄 Day %02d | Input file: %s%n", day, inputFile);
    System.out.printf(
        "🎄 Input: reading=%s | processing=%s%n", format(reading), format(processing));
    System.out.printf("🎄 Part 1: %s (in %s)%n", part1, format(part1Time));
    System.out.printf("🎄 Part 2: %s (in %s)%n", part2, format(part2Time));
    System.out.println("🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅🎅");
  }

  private static String format(Duration d) {
    long nanos = d.toNanos();
    if (nanos < 1_000) return nanos + "ns";
    if (nanos < 1_000_000) return String.format("%.2fµs", nanos / 1e3);
    if (nanos < 1_000_000_000) return String.format("%.2fms", nanos / 1e6);
    return String.format("%.3fs", nanos / 1e9);
  }

  /**
   * Day of the most recently unlocked puzzle. Puzzles unlock at midnight EST (UTC-5). Returns 1
   * before the event starts and {@link #LAST_DAY} after it ends.
   */
  static int currentDay() {
    ZoneOffset est = ZoneOffset.ofHours(-5);
    ZonedDateTime start = LocalDate.of(YEAR, 12, 1).atStartOfDay(est);
    ZonedDateTime now = ZonedDateTime.now(est);
    if (now.isBefore(start)) {
      return 1;
    }
    long day = Duration.between(start, now).toDays() + 1;
    return (int) Math.min(day, LAST_DAY);
  }

  public static void main(String[] args) {
    int exitCode = new CommandLine(new AdventOfCode()).execute(args);
    System.exit(exitCode);
  }
}
