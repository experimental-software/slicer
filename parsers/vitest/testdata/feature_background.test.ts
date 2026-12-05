import { describe, expect, test } from "vitest";

describe("Math", () => {
  let base: number;

  beforeEach(() => {
    // Given a base value of 10.
    base = 10;
  });

  afterEach(() => {
    // Then the base value is reset.
    base = 0;
  });

  test("adds to the base value", () => {
    // When 5 is added to the base value.
    const result = base + 5;

    // Then the result is 15.
    expect(result).toBe(15);
  });
});
