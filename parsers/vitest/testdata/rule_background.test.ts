import { describe, expect, test } from "vitest";

describe("Math", () => {
  describe("Numbers subtracted", () => {
    let base: number;

    beforeEach(() => {
      // Given a base value of 10.
      base = 10;
    });

    test("subtracts from the base value", () => {
      // When 4 is subtracted from the base value.
      const result = base - 4;

      // Then the result is 6.
      expect(result).toBe(6);
    });
  });
});
