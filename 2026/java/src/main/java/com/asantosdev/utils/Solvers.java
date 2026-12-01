package com.asantosdev.utils;

import com.asantosdev.solutions.Solver;

public final class Solvers {

  private Solvers() {}

  /** Creates a new solver for the given day by loading {@code com.asantosdev.solutions.DayNN}. */
  public static Solver forDay(int day) {
    String className = String.format("com.asantosdev.solutions.Day%02d", day);
    try {
      return (Solver) Class.forName(className).getDeclaredConstructor().newInstance();
    } catch (ClassNotFoundException e) {
      throw new IllegalArgumentException("No solver class " + className + " for day " + day, e);
    } catch (ReflectiveOperationException e) {
      throw new IllegalStateException("Could not instantiate " + className, e);
    }
  }
}
