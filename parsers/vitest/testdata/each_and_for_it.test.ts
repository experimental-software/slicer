import { describe, expect, it } from "vitest";

describe("Math", () => {
  it.each([
    [1, 2, 3],
    [5, 5, 10],
  ])("adds %i and %i to get %i", (a, b, expected) => {
    // Given the numbers a and b.
    // When the numbers are added.
    // Then the result is expected.
  });

  it.for([
    [2, 3, 6],
  ])("multiplies %i and %i to get %i", ([a, b, expected]) => {
    // Given the numbers a and b.
    // When the numbers are multiplied.
    // Then the result is expected.
  });
});
