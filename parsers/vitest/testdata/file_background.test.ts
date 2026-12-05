import { describe, expect, test } from "vitest";

let base: number;

beforeEach(() => {
  // Given a base value of 10.
  base = 10;
});

describe("Addition", () => {
  test("adds to the base value", () => {
    // When 5 is added to the base value.
    // Then the result is 15.
  });
});

describe("Subtraction", () => {
  beforeEach(() => {
    // And the base value is positive.
  });

  test("subtracts from the base value", () => {
    // When 4 is subtracted from the base value.
    // Then the result is 6.
  });
});
