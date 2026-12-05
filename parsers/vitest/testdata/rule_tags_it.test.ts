import { describe, expect, it } from "vitest";

describe("Math", () => {
  describe("two numbers are added", { tags: ["NumbersAdded"] }, () => {
    it("returns their sum", () => {
      // Given two numbers, 6 and 4.
      const [left, right] = [6, 4];

      // When the numbers are added.
      const sum = left + right;

      // Then the result is 10.
      expect(sum).toBe(10);
    });
  });
});
