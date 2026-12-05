import { describe, expect, test } from "vitest";

describe("Math", () => {
  test("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    // When the numbers are added.
    // Then the result is 5.
  });
});

describe("Broken", () => {
  test("never closed", () => {
    // Given an unterminated call below.
    expect(1).toBe(1)
