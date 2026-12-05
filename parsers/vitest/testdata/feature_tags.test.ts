import { describe, expect, test } from "vitest";

describe("Multiplying two numbers", { tags: ["Multiplication", "Arithmetic"] }, () => {
  test("returns their product", () => {
    // Given two numbers, 4 and 3.
    const [left, right] = [4, 3];

    // When the numbers are multiplied.
    const product = left * right;

    // Then the result is 12.
    expect(product).toBe(12);
  });
});
