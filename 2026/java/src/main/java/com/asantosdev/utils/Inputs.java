package com.asantosdev.utils;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.file.Files;
import java.nio.file.Path;

public final class Inputs {

  private Inputs() {}

  /** Downloads the input of a puzzle from adventofcode.com and saves it to {@code target}. */
  public static void download(String session, int year, int day, Path target)
      throws IOException, InterruptedException {
    if (session == null || session.isBlank()) {
      throw new IllegalArgumentException(
          "A session is needed to download inputs: set AOC_SESSION or pass --session");
    }

    URI uri = URI.create(String.format("https://adventofcode.com/%d/day/%d/input", year, day));
    HttpRequest request =
        HttpRequest.newBuilder(uri).header("Cookie", "session=" + session.trim()).GET().build();

    try (HttpClient client = HttpClient.newHttpClient()) {
      HttpResponse<String> response = client.send(request, HttpResponse.BodyHandlers.ofString());
      if (response.statusCode() != 200) {
        throw new IOException(
            "Downloading input failed with HTTP " + response.statusCode() + ": " + response.body());
      }
      Files.createDirectories(target.toAbsolutePath().getParent());
      Files.writeString(target, response.body());
    }
  }
}
