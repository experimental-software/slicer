import { describe, expect, it } from "vitest";

describe("Math", () => {
  it("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    const [left, right] = [2, 3];

    // When the numbers are added.
    const sum = left + right;

    // Then the result is 5.
    expect(sum).toBe(5);
  });
});
