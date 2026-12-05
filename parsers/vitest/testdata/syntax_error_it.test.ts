import { describe, expect, it } from "vitest";

describe("Math", () => {
  it("adds two numbers", () => {
    // Given two numbers, 2 and 3.
    // When the numbers are added.
    // Then the result is 5.
  });
});

describe("Broken", () => {
  it("never closed", () => {
    // Given an unterminated call below.
    expect(1).toBe(1)
