import { describe, expect, test } from "vitest";

describe("Math", () => {
  describe("Numbers subtracted", () => {
    test("returns their difference", () => {
      // Given two numbers, 7 and 2.
      const [left, right] = [7, 2];

      // When the second number is subtracted from the first.
      const difference = left - right;

      // Then the result is 5.
      expect(difference).toBe(5);
    });
  });
});
