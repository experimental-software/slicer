import { describe, expect, test } from "vitest";

describe("Math", () => {
  test("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    const [left, right] = [2, 3];

    // When the numbers are added.
    const sum = left + right;

    // Then the result is 5.
    expect(sum).toBe(5);
  });
});
