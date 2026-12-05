using Shared;

namespace AoC2025.Tests;

public class Day3Tests
{
  [Test]
  public async Task PartOneTest()
  {
    // Arrange
    var input = await InputReader.ReadTestInputAsync(2025, 3);
    const ulong expectedResult = 357;
    
    // Act
    var result = Day3.PartOne(input);
    
    // Assert
    await Assert.That(result).IsEqualTo(expectedResult);
  }
  
  [Test]
  [Arguments("987654321111111", 98)]
  [Arguments("811111111111119", 89)]
  [Arguments("234234234234278", 78)]
  [Arguments("818181911112111", 92)]
  [Arguments("396373442834322", 98)]
  public async Task PartOneMiniTest(string input, ulong expectedResult)
  {
    // Arrange & Act
    var result = Day3.PartOne([input]);

    // Assert
    await Assert.That(result).IsEqualTo(expectedResult);
  }
  
  [Test]
  public async Task PartTwoTest()
  {
    // Arrange
    var input = await InputReader.ReadTestInputAsync(2025, 3);
    const ulong expectedResult = 3121910778619;
    
    // Act
    var result = Day3.PartTwo(input);
    
    // Assert
    await Assert.That(result).IsEqualTo(expectedResult);
  }
   
  [Test]
  [Arguments("987654321111111", 987654321111)]
  [Arguments("811111111111119", 811111111119)]
  [Arguments("234234234234278", 434234234278)]
  [Arguments("818181911112111", 888911112111)]
  [Arguments("396373442834322", 967442834322)]
  public async Task PartTwoMiniTest(string input, ulong expectedResult)
  {
    // Arrange & Act
    var result = Day3.PartTwo([input]);

    // Assert
    await Assert.That(result).IsEqualTo(expectedResult);
  } 
}