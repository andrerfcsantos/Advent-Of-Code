/* Monotonic high-resolution clock. Unix.gettimeofday only has ~1ms
   resolution on Windows, which is too coarse to time puzzle parts. */
#include <caml/mlvalues.h>
#include <caml/alloc.h>

#ifdef _WIN32
#include <windows.h>

value aoc_clock_ns(value unit) {
  static LARGE_INTEGER freq = {0};
  LARGE_INTEGER now;
  (void)unit;
  if (freq.QuadPart == 0) QueryPerformanceFrequency(&freq);
  QueryPerformanceCounter(&now);
  return caml_copy_double((double)now.QuadPart * 1e9 / (double)freq.QuadPart);
}
#else
#include <time.h>

value aoc_clock_ns(value unit) {
  struct timespec ts;
  (void)unit;
  clock_gettime(CLOCK_MONOTONIC, &ts);
  return caml_copy_double((double)ts.tv_sec * 1e9 + (double)ts.tv_nsec);
}
#endif
