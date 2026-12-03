package com.asantosdev.solutions;

import com.asantosdev.utils.ReadUtils;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.stream.Collectors;

public class Day01 implements Solver {

  private List<Integer> ids;

  @Override
  public void processInput(String input) {
    var lines = ReadUtils.nonEmptyLines(input);
    ids = lines.stream()
            .filter((l) -> !l.isEmpty())
            .map(Integer::parseInt)
            .toList();
  }

  private record IdFreq(int id, int freq){}

  @Override
  public String part1() {

    var map = new HashMap<Integer, Integer>();

    for (var id : ids) {
      var currentCount = map.getOrDefault(id, 0);
      map.put(id, currentCount + 1);
    }

    var idfreqs = new ArrayList<IdFreq>();

    for (var e : map.entrySet()) {
      var id =  e.getKey();
      var count = e.getValue();
      idfreqs.add(new IdFreq(id, count));
    }

    idfreqs.sort(Comparator.comparingInt(a -> a.freq));


    return "";
  }

  @Override
  public String part2() {
    return "";
  }
}
