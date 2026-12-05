import { describe, expect, test } from "vitest";

let TAGS = ["Multiplication"];

describe("Math", () => {
  test("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    // When the numbers are added.
    // Then the result is 5.
  });
});

describe("Multiplying two numbers", { tags: TAGS }, () => {
  test("returns their product", () => {
    // Given two numbers, 4 and 3.
    // When the numbers are multiplied.
    // Then the result is 12.
  });
});
