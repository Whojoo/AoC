using Shared;

namespace AoC2025;

public static class Day3
{
  public static void Run()
  {
    var lines = InputReader.ReadChallengeInput(2025, 3);

    Console.WriteLine($"Part one: {PartOne(lines)}");
    Console.WriteLine($"Part two: {PartTwo(lines)}");
  }

  public static ulong PartOne(string[] input)
  {
    return input.Aggregate((ulong)0, (current, line) =>
    {
      var leftHighest = '0';
      var rightHighest = '0';

      foreach (var character in line)
      {
        if (character >= rightHighest)
          (leftHighest, rightHighest) = (rightHighest > leftHighest ? rightHighest : leftHighest, character);
        else if (rightHighest > leftHighest)
          (leftHighest, rightHighest) = (rightHighest, character);
      }

      return current + ulong.Parse($"{leftHighest}{rightHighest}");
    });
  }

  public static ulong PartTwo(string[] input)
  {
    return input
      .Select(MapToBatteries)
      .Aggregate((ulong)0, (current, line) =>
      {
        var batteries = Enumerable.Repeat('0', 12).ToArray();

        // foreach (var character in line.Where(character => character >= line[^1] || CanShiftForward(batteries)))
        // {
        //   batteries = ShiftForward(batteries, character);
        // }

        return current + ulong.Parse(string.Join(string.Empty, batteries));
      });
  }

  private static bool CanShiftForward(char[] batteries)
  {
    for (var i = 0; i < batteries.Length - 2; i++)
    {
      if (batteries[i + 1] > batteries[i])
        return true;
    }

    return false;
  }

  private static char[] ShiftForward(char[] batteries, char character)
  {
    var previousValue = character;

    // for (var i = batteries.Length - 1; i >= 0; i--)
    // {
    //   return batteries;
    // }


    return batteries;
  }

  private static Battery[] MapToBatteries(this string line)
  {
    var batteries = new Battery[line.Length];

    for (var i = 0; i < line.Length; i++)
    {
      batteries[i] = new Battery(line[i], i);
    }

    return batteries;
  }

  record Battery(char Number, int Index);
}