import { describe, expect, it } from "vitest";

describe.only("Math", () => {
  it.skip("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    // When the numbers are added.
    // Then the result is 5.
  });

  it.only("divides two numbers", () => {
    // Given two numbers, 20 and 5.
    // When the first number is divided by the second.
    // Then the result is 4.
  });
});

describe.skip("Division", () => {
  it("divides by zero", () => {
    // Given the numbers 10 and 0.
    // When the first number is divided by the second.
    // Then the result is infinity.
  });
});
