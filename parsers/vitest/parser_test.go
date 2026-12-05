// Copyright (C) 2026 Jan Mewes
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vitest

import (
	"testing"

	messages "github.com/cucumber/messages/go/v28"
	"github.com/jmewes/slicer/core"
)

const expectedTopLevelDescribe = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedMultipleTopLevelDescribes1 = `Feature: Addition

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedMultipleTopLevelDescribes2 = `Feature: Subtraction

  Scenario: subtracts two numbers
    Given two numbers, 7 and 2.
    When the second number is subtracted from the first.
    Then the result is 5.

`

const expectedFeatureTags = `@Multiplication @Arithmetic
Feature: Multiplying two numbers

  Scenario: returns their product
    Given two numbers, 4 and 3.
    When the numbers are multiplied.
    Then the result is 12.

`

const expectedTagsWithAtSign = `@Addition @Arithmetic
Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedTagsThirdArgument = `@Addition
Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedTagsConstVariable = `@Multiplication
Feature: Multiplying two numbers

  Scenario: returns their product
    Given two numbers, 4 and 3.
    When the numbers are multiplied.
    Then the result is 12.

`

const expectedTagsShorthand = `@Multiplication
Feature: Multiplying two numbers

  Scenario: returns their product
    Given two numbers, 4 and 3.
    When the numbers are multiplied.
    Then the result is 12.

`

const expectedRule = `Feature: Math

  Rule: Numbers subtracted

    Scenario: returns their difference
      Given two numbers, 7 and 2.
      When the second number is subtracted from the first.
      Then the result is 5.

`

const expectedRuleTags = `Feature: Math

  @NumbersAdded
  Rule: two numbers are added

    Scenario: returns their sum
      Given two numbers, 6 and 4.
      When the numbers are added.
      Then the result is 10.

`

const expectedScenarioTags = `Feature: Math

  @Smoke
  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedTestsAndRules = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

  Rule: Numbers subtracted

    Scenario: returns their difference
      Given two numbers, 7 and 2.
      When the second number is subtracted from the first.
      Then the result is 5.

`

const expectedFeatureBackground = `Feature: Math

  Background:
    Given a base value of 10.

  Scenario: adds to the base value
    When 5 is added to the base value.
    Then the result is 15.

`

const expectedFeatureBackgroundAll = `Feature: Math

  Background:
    Given a base value of 10.

  Scenario: adds to the base value
    When 5 is added to the base value.
    Then the result is 15.

`

const expectedRuleBackground = `Feature: Math

  Rule: Numbers subtracted

    Background:
      Given a base value of 10.

    Scenario: subtracts from the base value
      When 4 is subtracted from the base value.
      Then the result is 6.

`

const expectedFileBackground1 = `Feature: Addition

  Background:
    Given a base value of 10.

  Scenario: adds to the base value
    When 5 is added to the base value.
    Then the result is 15.

`

const expectedFileBackground2 = `Feature: Subtraction

  Background:
    Given a base value of 10.
    And the base value is positive.

  Scenario: subtracts from the base value
    When 4 is subtracted from the base value.
    Then the result is 6.

`

const expectedModifiers1 = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

  Scenario: divides two numbers
    Given two numbers, 20 and 5.
    When the first number is divided by the second.
    Then the result is 4.

`

const expectedModifiers2 = `Feature: Division

  Scenario: divides by zero
    Given the numbers 10 and 0.
    When the first number is divided by the second.
    Then the result is infinity.

`

const expectedEachAndFor = `Feature: Math

  Scenario: adds %i and %i to get %i
    Given the numbers a and b.
    When the numbers are added.
    Then the result is expected.

  Scenario: multiplies %i and %i to get %i
    Given the numbers a and b.
    When the numbers are multiplied.
    Then the result is expected.

`

const expectedAsyncCallbacks = `Feature: Math

  Scenario: adds two numbers asynchronously
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

  Scenario: subtracts two numbers with a function
    Given two numbers, 7 and 2.
    When the second number is subtracted from the first.
    Then the result is 5.

`

const expectedTimeoutArgument = `Feature: Math

  Scenario: multiplies numbers within the time limit
    Given two numbers, 4 and 3.
    When the numbers are multiplied.
    Then the result is 12.

`

const expectedTodoRelaxed = `Feature: Math

  Scenario: calculates the square root of negative numbers

`

const expectedNoStepsRelaxed = `Feature: Math

  Scenario: adds two numbers

`

const expectedShouldPrefix = `Feature: Math

  Scenario: add two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedNoEnclosingDescribeRelaxed = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedTooDeepDescribeRelaxed = `Feature: Math

  Rule: Numbers added

    Scenario: adds two numbers
      Given two numbers, 4 and 1.
      When the numbers are added.
      Then the result is 5.

`

const expectedUnresolvableDescribeTagsRelaxed = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

const expectedUnresolvableTestTagsRelaxed = `Feature: Math

  Scenario: subtracts two numbers
    Given two numbers, 7 and 2.
    When the second number is subtracted from the first.
    Then the result is 5.

`

const expectedSyntaxError = `Feature: Math

  Scenario: adds two numbers
    Given two numbers, 2 and 3.
    When the numbers are added.
    Then the result is 5.

`

func TestParseSpecFile_top_level_describe(t *testing.T) {
	// Given a test file with a top-level describe "Math" containing one test
	specPath := "testdata/top_level_describe.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then a single feature "Math" with one scenario is produced
	assertDocuments(t, docs, expectedTopLevelDescribe)

	// And the document URI is derived from the file path and the describe name
	assertURI(t, docs[0], "testdata/top-level-describe/math")
}

func TestParseSpecFile_top_level_describe_it(t *testing.T) {
	// Given a test file with a top-level describe "Math" containing one test (using "it" instead of "test")
	specPath := "testdata/top_level_describe_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then a single feature "Math" with one scenario is produced
	assertDocuments(t, docs, expectedTopLevelDescribe)

	// And the document URI is derived from the file path and the describe name
	assertURI(t, docs[0], "testdata/top-level-describe-it/math")
}

func TestParseSpecFile_multiple_top_level_describes(t *testing.T) {
	// Given a test file with the two top-level describes "Addition" and "Subtraction"
	specPath := "testdata/multiple_top_level_describes.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then each top-level describe becomes its own feature
	assertDocuments(t, docs, expectedMultipleTopLevelDescribes1, expectedMultipleTopLevelDescribes2)
}

func TestParseSpecFile_multiple_top_level_describes_it(t *testing.T) {
	// Given a test file with the two top-level describes "Addition" and "Subtraction" (using "it" instead of "test")
	specPath := "testdata/multiple_top_level_describes_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then each top-level describe becomes its own feature
	assertDocuments(t, docs, expectedMultipleTopLevelDescribes1, expectedMultipleTopLevelDescribes2)
}

func TestParseSpecFile_feature_tags(t *testing.T) {
	// Given a top-level describe with the tags "Multiplication" and "Arithmetic"
	specPath := "testdata/feature_tags.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then both tags are placed on the feature
	assertDocuments(t, docs, expectedFeatureTags)
}

func TestParseSpecFile_feature_tags_it(t *testing.T) {
	// Given a top-level describe with the tags "Multiplication" and "Arithmetic" (using "it" instead of "test")
	specPath := "testdata/feature_tags_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then both tags are placed on the feature
	assertDocuments(t, docs, expectedFeatureTags)
}

func TestParseSpecFile_tags_with_at_sign(t *testing.T) {
	// Given tags where one already starts with "@" and one does not
	specPath := "testdata/tags_with_at_sign.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then "@" is prepended only where it is missing
	assertDocuments(t, docs, expectedTagsWithAtSign)
}

func TestParseSpecFile_tags_with_at_sign_it(t *testing.T) {
	// Given tags where one already starts with "@" and one does not (using "it" instead of "test")
	specPath := "testdata/tags_with_at_sign_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then "@" is prepended only where it is missing
	assertDocuments(t, docs, expectedTagsWithAtSign)
}

func TestParseSpecFile_tags_third_argument(t *testing.T) {
	// Given a describe whose options object is the third argument and has another key
	specPath := "testdata/tags_third_argument.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is used and the other key is ignored
	assertDocuments(t, docs, expectedTagsThirdArgument)
}

func TestParseSpecFile_tags_third_argument_it(t *testing.T) {
	// Given a describe whose options object is the third argument and has another key (using "it" instead of "test")
	specPath := "testdata/tags_third_argument_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is used and the other key is ignored
	assertDocuments(t, docs, expectedTagsThirdArgument)
}

func TestParseSpecFile_tags_const_variable(t *testing.T) {
	// Given a describe whose tags are passed as a const variable declared in the same file
	specPath := "testdata/tags_const_variable.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tags of the const array are placed on the feature
	assertDocuments(t, docs, expectedTagsConstVariable)
}

func TestParseSpecFile_tags_const_variable_it(t *testing.T) {
	// Given a describe whose tags are passed as a const variable declared in the same file (using "it" instead of "test")
	specPath := "testdata/tags_const_variable_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tags of the const array are placed on the feature
	assertDocuments(t, docs, expectedTagsConstVariable)
}

func TestParseSpecFile_tags_shorthand(t *testing.T) {
	// Given a describe with the shorthand options object "{ tags }" and a const named "tags"
	specPath := "testdata/tags_shorthand.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tags of the const array are placed on the feature
	assertDocuments(t, docs, expectedTagsShorthand)
}

func TestParseSpecFile_tags_shorthand_it(t *testing.T) {
	// Given a describe with the shorthand options object "{ tags }" and a const named "tags" (using "it" instead of "test")
	specPath := "testdata/tags_shorthand_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tags of the const array are placed on the feature
	assertDocuments(t, docs, expectedTagsShorthand)
}

func TestParseSpecFile_rule(t *testing.T) {
	// Given a top-level describe "Math" containing the nested describe "Numbers subtracted"
	specPath := "testdata/rule.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the nested describe becomes a rule of the feature
	assertDocuments(t, docs, expectedRule)
}

func TestParseSpecFile_rule_it(t *testing.T) {
	// Given a top-level describe "Math" containing the nested describe "Numbers subtracted" (using "it" instead of "test")
	specPath := "testdata/rule_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the nested describe becomes a rule of the feature
	assertDocuments(t, docs, expectedRule)
}

func TestParseSpecFile_rule_tags(t *testing.T) {
	// Given a nested describe with the tag "NumbersAdded"
	specPath := "testdata/rule_tags.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is placed on the rule and not on the feature
	assertDocuments(t, docs, expectedRuleTags)
}

func TestParseSpecFile_rule_tags_it(t *testing.T) {
	// Given a nested describe with the tag "NumbersAdded" (using "it" instead of "test")
	specPath := "testdata/rule_tags_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is placed on the rule and not on the feature
	assertDocuments(t, docs, expectedRuleTags)
}

func TestParseSpecFile_scenario_tags(t *testing.T) {
	// Given a test with the tag "Smoke"
	specPath := "testdata/scenario_tags.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is placed on the scenario
	assertDocuments(t, docs, expectedScenarioTags)
}

func TestParseSpecFile_scenario_tags_it(t *testing.T) {
	// Given a test with the tag "Smoke" (using "it" instead of "test")
	specPath := "testdata/scenario_tags_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the tag is placed on the scenario
	assertDocuments(t, docs, expectedScenarioTags)
}

func TestParseSpecFile_tests_and_rules(t *testing.T) {
	// Given a describe in which a nested describe comes before a directly contained test
	specPath := "testdata/tests_and_rules.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then a single feature is produced with the scenario placed before the rule
	assertDocuments(t, docs, expectedTestsAndRules)
}

func TestParseSpecFile_tests_and_rules_it(t *testing.T) {
	// Given a describe in which a nested describe comes before a directly contained test (using "it" instead of "test")
	specPath := "testdata/tests_and_rules_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then a single feature is produced with the scenario placed before the rule
	assertDocuments(t, docs, expectedTestsAndRules)
}

func TestParseSpecFile_feature_background(t *testing.T) {
	// Given a top-level describe with a "beforeEach" containing a "Given" comment and an "afterEach" containing a "Then" comment
	specPath := "testdata/feature_background.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a feature background step and the "afterEach" comment appears nowhere
	assertDocuments(t, docs, expectedFeatureBackground)
}

func TestParseSpecFile_feature_background_it(t *testing.T) {
	// Given a top-level describe with a "beforeEach" containing a "Given" comment and an "afterEach" containing a "Then" comment (using "it" instead of "test")
	specPath := "testdata/feature_background_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a feature background step and the "afterEach" comment appears nowhere
	assertDocuments(t, docs, expectedFeatureBackground)
}

func TestParseSpecFile_feature_background_all(t *testing.T) {
	// Given a top-level describe with a "beforeAll" containing a "Given" comment and an "afterAll" containing a "Then" comment
	specPath := "testdata/feature_background_all.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a feature background step and the "afterAll" comment appears nowhere
	assertDocuments(t, docs, expectedFeatureBackgroundAll)
}

func TestParseSpecFile_feature_background_all_it(t *testing.T) {
	// Given a top-level describe with a "beforeAll" containing a "Given" comment and an "afterAll" containing a "Then" comment (using "it" instead of "test")
	specPath := "testdata/feature_background_all_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a feature background step and the "afterAll" comment appears nowhere
	assertDocuments(t, docs, expectedFeatureBackgroundAll)
}

func TestParseSpecFile_rule_background(t *testing.T) {
	// Given a nested describe with a "beforeEach" containing a "Given" comment
	specPath := "testdata/rule_background.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a background step of the rule only
	assertDocuments(t, docs, expectedRuleBackground)
}

func TestParseSpecFile_rule_background_it(t *testing.T) {
	// Given a nested describe with a "beforeEach" containing a "Given" comment (using "it" instead of "test")
	specPath := "testdata/rule_background_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the "Given" comment becomes a background step of the rule only
	assertDocuments(t, docs, expectedRuleBackground)
}

func TestParseSpecFile_file_background(t *testing.T) {
	// Given a "beforeEach" outside any describe and two top-level describes, one with its own "beforeEach"
	specPath := "testdata/file_background.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the file-level step is a background step of every feature, before the describe's own steps
	assertDocuments(t, docs, expectedFileBackground1, expectedFileBackground2)
}

func TestParseSpecFile_file_background_it(t *testing.T) {
	// Given a "beforeEach" outside any describe and two top-level describes, one with its own "beforeEach" (using "it" instead of "test")
	specPath := "testdata/file_background_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the file-level step is a background step of every feature, before the describe's own steps
	assertDocuments(t, docs, expectedFileBackground1, expectedFileBackground2)
}

func TestParseSpecFile_modifiers(t *testing.T) {
	// Given tests and describes using the modifiers ".skip" and ".only"
	specPath := "testdata/modifiers.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the modifiers are ignored and the calls are mapped like the plain calls
	assertDocuments(t, docs, expectedModifiers1, expectedModifiers2)
}

func TestParseSpecFile_modifiers_it(t *testing.T) {
	// Given tests and describes using the modifiers ".skip" and ".only" (using "it" instead of "test")
	specPath := "testdata/modifiers_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the modifiers are ignored and the calls are mapped like the plain calls
	assertDocuments(t, docs, expectedModifiers1, expectedModifiers2)
}

func TestParseSpecFile_each_and_for(t *testing.T) {
	// Given tests using "test.each([...])" and "test.for([...])" with a data table
	specPath := "testdata/each_and_for.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then one scenario per call is produced, named with the raw title
	assertDocuments(t, docs, expectedEachAndFor)
}

func TestParseSpecFile_each_and_for_it(t *testing.T) {
	// Given tests using "test.each([...])" and "test.for([...])" with a data table (using "it" instead of "test")
	specPath := "testdata/each_and_for_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then one scenario per call is produced, named with the raw title
	assertDocuments(t, docs, expectedEachAndFor)
}

func TestParseSpecFile_async_callbacks(t *testing.T) {
	// Given tests with an async arrow function and an async function as callback
	specPath := "testdata/async_callbacks.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then both are mapped like synchronous tests
	assertDocuments(t, docs, expectedAsyncCallbacks)
}

func TestParseSpecFile_async_callbacks_it(t *testing.T) {
	// Given tests with an async arrow function and an async function as callback (using "it" instead of "test")
	specPath := "testdata/async_callbacks_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then both are mapped like synchronous tests
	assertDocuments(t, docs, expectedAsyncCallbacks)
}

func TestParseSpecFile_timeout_argument(t *testing.T) {
	// Given a test with a trailing numeric timeout argument
	specPath := "testdata/timeout_argument.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the timeout argument is ignored
	assertDocuments(t, docs, expectedTimeoutArgument)
}

func TestParseSpecFile_timeout_argument_it(t *testing.T) {
	// Given a test with a trailing numeric timeout argument (using "it" instead of "test")
	specPath := "testdata/timeout_argument_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the timeout argument is ignored
	assertDocuments(t, docs, expectedTimeoutArgument)
}

func TestParseSpecFile_todo_strict(t *testing.T) {
	// Given a test.todo call without callback and relaxed mode disabled
	specPath := "testdata/todo_strict.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then no feature is produced
	assertDocuments(t, docs)
}

func TestParseSpecFile_todo_strict_it(t *testing.T) {
	// Given a test.todo call without callback and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/todo_strict_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then no feature is produced
	assertDocuments(t, docs)
}

func TestParseSpecFile_todo_relaxed(t *testing.T) {
	// Given a test.todo call without callback and relaxed mode enabled
	specPath := "testdata/todo_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then a scenario without steps is produced
	assertDocuments(t, docs, expectedTodoRelaxed)
}

func TestParseSpecFile_todo_relaxed_it(t *testing.T) {
	// Given a test.todo call without callback and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/todo_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then a scenario without steps is produced
	assertDocuments(t, docs, expectedTodoRelaxed)
}

func TestParseSpecFile_no_steps_strict(t *testing.T) {
	// Given a test without any Given/When/Then comment and relaxed mode disabled
	specPath := "testdata/no_steps_strict.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then no feature is produced
	assertDocuments(t, docs)
}

func TestParseSpecFile_no_steps_strict_it(t *testing.T) {
	// Given a test without any Given/When/Then comment and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/no_steps_strict_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then no feature is produced
	assertDocuments(t, docs)
}

func TestParseSpecFile_no_steps_relaxed(t *testing.T) {
	// Given a test without any Given/When/Then comment and relaxed mode enabled
	specPath := "testdata/no_steps_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then a scenario without steps is produced
	assertDocuments(t, docs, expectedNoStepsRelaxed)
}

func TestParseSpecFile_no_steps_relaxed_it(t *testing.T) {
	// Given a test without any Given/When/Then comment and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/no_steps_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then a scenario without steps is produced
	assertDocuments(t, docs, expectedNoStepsRelaxed)
}

func TestParseSpecFile_should_prefix(t *testing.T) {
	// Given a test whose title starts with "should "
	specPath := "testdata/should_prefix.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the prefix is stripped from the scenario name
	assertDocuments(t, docs, expectedShouldPrefix)
}

func TestParseSpecFile_should_prefix_it(t *testing.T) {
	// Given a test whose title starts with "should " (using "it" instead of "test")
	specPath := "testdata/should_prefix_it.test.ts"

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, false)

	// Then the prefix is stripped from the scenario name
	assertDocuments(t, docs, expectedShouldPrefix)
}

func TestParseSpecFile_no_enclosing_describe_strict(t *testing.T) {
	// Given a test without enclosing describe next to a valid describe and relaxed mode disabled
	specPath := "testdata/no_enclosing_describe_strict.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/no_enclosing_describe_strict.test.ts:11: test \"subtracts two numbers\" has no enclosing describe")
}

func TestParseSpecFile_no_enclosing_describe_strict_it(t *testing.T) {
	// Given a test without enclosing describe next to a valid describe and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/no_enclosing_describe_strict_it.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/no_enclosing_describe_strict_it.test.ts:11: test \"subtracts two numbers\" has no enclosing describe")
}

func TestParseSpecFile_no_enclosing_describe_relaxed(t *testing.T) {
	// Given a test without enclosing describe next to a valid describe and relaxed mode enabled
	specPath := "testdata/no_enclosing_describe_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the test without enclosing describe is skipped
	assertDocuments(t, docs, expectedNoEnclosingDescribeRelaxed)
}

func TestParseSpecFile_no_enclosing_describe_relaxed_it(t *testing.T) {
	// Given a test without enclosing describe next to a valid describe and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/no_enclosing_describe_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the test without enclosing describe is skipped
	assertDocuments(t, docs, expectedNoEnclosingDescribeRelaxed)
}

func TestParseSpecFile_too_deep_describe_strict(t *testing.T) {
	// Given a describe nested three levels deep and relaxed mode disabled
	specPath := "testdata/too_deep_describe_strict.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/too_deep_describe_strict.test.ts:5: describe \"Positive numbers\" is nested more than 2 levels deep")
}

func TestParseSpecFile_too_deep_describe_strict_it(t *testing.T) {
	// Given a describe nested three levels deep and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/too_deep_describe_strict_it.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/too_deep_describe_strict_it.test.ts:5: describe \"Positive numbers\" is nested more than 2 levels deep")
}

func TestParseSpecFile_too_deep_describe_relaxed(t *testing.T) {
	// Given a describe nested three levels deep and relaxed mode enabled
	specPath := "testdata/too_deep_describe_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the too deeply nested describe and its content are skipped
	assertDocuments(t, docs, expectedTooDeepDescribeRelaxed)
}

func TestParseSpecFile_too_deep_describe_relaxed_it(t *testing.T) {
	// Given a describe nested three levels deep and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/too_deep_describe_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the too deeply nested describe and its content are skipped
	assertDocuments(t, docs, expectedTooDeepDescribeRelaxed)
}

func TestParseSpecFile_unresolvable_describe_tags_strict(t *testing.T) {
	// Given a describe whose tags refer to a "let" variable and relaxed mode disabled
	specPath := "testdata/unresolvable_describe_tags_strict.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/unresolvable_describe_tags_strict.test.ts:13: describe \"Multiplying two numbers\" has tags that cannot be resolved")
}

func TestParseSpecFile_unresolvable_describe_tags_strict_it(t *testing.T) {
	// Given a describe whose tags refer to a "let" variable and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/unresolvable_describe_tags_strict_it.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/unresolvable_describe_tags_strict_it.test.ts:13: describe \"Multiplying two numbers\" has tags that cannot be resolved")
}

func TestParseSpecFile_unresolvable_describe_tags_relaxed(t *testing.T) {
	// Given a describe whose tags refer to a "let" variable and relaxed mode enabled
	specPath := "testdata/unresolvable_describe_tags_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the describe carrying the tags is skipped
	assertDocuments(t, docs, expectedUnresolvableDescribeTagsRelaxed)
}

func TestParseSpecFile_unresolvable_describe_tags_relaxed_it(t *testing.T) {
	// Given a describe whose tags refer to a "let" variable and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/unresolvable_describe_tags_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the describe carrying the tags is skipped
	assertDocuments(t, docs, expectedUnresolvableDescribeTagsRelaxed)
}

func TestParseSpecFile_unresolvable_test_tags_strict(t *testing.T) {
	// Given a test whose tags are computed by a function call and relaxed mode disabled
	specPath := "testdata/unresolvable_test_tags_strict.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/unresolvable_test_tags_strict.test.ts:4: test \"adds two numbers\" has tags that cannot be resolved")
}

func TestParseSpecFile_unresolvable_test_tags_strict_it(t *testing.T) {
	// Given a test whose tags are computed by a function call and relaxed mode disabled (using "it" instead of "test")
	specPath := "testdata/unresolvable_test_tags_strict_it.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then an error with file, line and reason is returned together with no documents
	assertViolation(t, docs, err, "testdata/unresolvable_test_tags_strict_it.test.ts:4: test \"adds two numbers\" has tags that cannot be resolved")
}

func TestParseSpecFile_unresolvable_test_tags_relaxed(t *testing.T) {
	// Given a test whose tags are computed by a function call and relaxed mode enabled
	specPath := "testdata/unresolvable_test_tags_relaxed.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the test carrying the tags is skipped
	assertDocuments(t, docs, expectedUnresolvableTestTagsRelaxed)
}

func TestParseSpecFile_unresolvable_test_tags_relaxed_it(t *testing.T) {
	// Given a test whose tags are computed by a function call and relaxed mode enabled (using "it" instead of "test")
	specPath := "testdata/unresolvable_test_tags_relaxed_it.test.ts"
	// And relaxed mode is enabled

	// When the spec file gets parsed
	docs := mustParseSpecFile(t, specPath, true)

	// Then only the test carrying the tags is skipped
	assertDocuments(t, docs, expectedUnresolvableTestTagsRelaxed)
}

func TestParseSpecFile_syntax_error(t *testing.T) {
	// Given a test file with a well-formed describe followed by an unterminated one
	specPath := "testdata/syntax_error.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then the documents parsed so far are returned together with a non-nil error
	if err == nil {
		t.Fatalf("Expected a non-nil error for malformed input")
	}
	assertDocuments(t, docs, expectedSyntaxError)
}

func TestParseSpecFile_syntax_error_it(t *testing.T) {
	// Given a test file with a well-formed describe followed by an unterminated one (using "it" instead of "test")
	specPath := "testdata/syntax_error_it.test.ts"

	// When the spec file gets parsed
	docs, err := ParseSpecFile(specPath, false)

	// Then the documents parsed so far are returned together with a non-nil error
	if err == nil {
		t.Fatalf("Expected a non-nil error for malformed input")
	}
	assertDocuments(t, docs, expectedSyntaxError)
}

// mustParseSpecFile parses the spec file and fails the test on any error.
func mustParseSpecFile(t *testing.T, path string, relaxed bool) []*messages.GherkinDocument {
	t.Helper()
	docs, err := ParseSpecFile(path, relaxed)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	return docs
}

// assertDocuments checks that exactly the expected feature file texts were
// rendered, in order.
func assertDocuments(t *testing.T, docs []*messages.GherkinDocument, expected ...string) {
	t.Helper()
	if len(docs) != len(expected) {
		t.Fatalf("Expected %d GherkinDocuments, got %d", len(expected), len(docs))
	}
	for i, doc := range docs {
		actual := core.RenderFeatureDocument(doc)
		if actual != expected[i] {
			t.Errorf("Unexpected feature %d.\nExpected:\n%s\nActual:\n%s", i+1, expected[i], actual)
		}
	}
}

func assertURI(t *testing.T, doc *messages.GherkinDocument, expected string) {
	t.Helper()
	if doc.Uri != expected {
		t.Errorf("Expected URI '%s', got '%s'", expected, doc.Uri)
	}
}

// assertViolation checks that parsing failed with the expected error and
// produced no documents at all.
func assertViolation(t *testing.T, docs []*messages.GherkinDocument, err error, expected string) {
	t.Helper()
	if err == nil {
		t.Fatalf("Expected error '%s', got none", expected)
	}
	if err.Error() != expected {
		t.Errorf("Expected error '%s', got '%s'", expected, err.Error())
	}
	if len(docs) != 0 {
		t.Errorf("Expected no GherkinDocuments, got %d", len(docs))
	}
}
