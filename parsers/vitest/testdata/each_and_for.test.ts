import { describe, expect, test } from "vitest";

describe("Math", () => {
  test.each([
    [1, 2, 3],
    [5, 5, 10],
  ])("adds %i and %i to get %i", (a, b, expected) => {
    // Given the numbers a and b.
    // When the numbers are added.
    // Then the result is expected.
  });

  test.for([
    [2, 3, 6],
  ])("multiplies %i and %i to get %i", ([a, b, expected]) => {
    // Given the numbers a and b.
    // When the numbers are multiplied.
    // Then the result is expected.
  });
});
