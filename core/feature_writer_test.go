package core

import (
	"os"
	"path/filepath"
	"testing"

	messages "github.com/cucumber/messages/go/v28"
	"github.com/jmewes/slicer/parsers/javascript"
)

func TestCalculateFeaturePath(t *testing.T) {
	t.Run("nested describe section", func(t *testing.T) {
		// Given a URI for a nested describe section in a test file
		originalUri := "components/input/add-item-button/add-item-button.component.spec.ts/AddItemButtonComponent/NestedSection"

		// When the feature file path is calculated
		actual := CalculateFeaturePath(originalUri)

		// Then for everything after the test file, the "/" is replaced with "."
		expected := "components/input/add-item-button/AddItemButtonComponent.NestedSection"
		if actual != expected {
			t.Errorf("Expected %s, but got %s", expected, actual)
		}
	})

	t.Run("single describe section", func(t *testing.T) {
		// Given a URI for a single describe section in a test file
		originalUri := "components/input/add-item-button/add-item-button.component.spec.ts/AddItemButtonComponent"

		// When the feature file path is calculated
		actual := CalculateFeaturePath(originalUri)

		// Then the test file name gets discarded
		expected := "components/input/add-item-button/AddItemButtonComponent"
		if actual != expected {
			t.Errorf("Expected %s, but got %s", expected, actual)
		}
	})
}

func TestWriteFeatureFiles_NestedSubDirectories(t *testing.T) {
	// Scenario: create nested sub-directories

	// Given a spec file "src/app/shared/utils.spec.ts" (relative to the "testdata" source directory)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	err = os.Chdir("testdata")
	if err != nil {
		t.Fatalf("Failed to chdir to testdata: %v", err)
	}
	defer os.Chdir(cwd)

	specPath := filepath.Join("src", "app", "shared", "utils.spec.ts")

	// When the spec file gets parsed into Gherkin documents
	docs, err := javascript.ParseSpecFile(specPath, true)
	if err != nil {
		t.Fatalf("Failed to parse spec file: %v", err)
	}

	// And the feature files created
	targetDir := t.TempDir()
	err = WriteFeatureFiles(docs, targetDir)
	if err != nil {
		t.Fatalf("Failed to write feature files: %v", err)
	}

	// Then the directory "src" exists (relative to the tempory target directory)
	if _, err := os.Stat(filepath.Join(targetDir, "src")); os.IsNotExist(err) {
		t.Errorf("Directory 'src' does not exist")
	}

	// And the directory "src/app" exists
	if _, err := os.Stat(filepath.Join(targetDir, "src", "app")); os.IsNotExist(err) {
		t.Errorf("Directory 'src/app' does not exist")
	}

	// And the directory "src/app/shared" exists
	if _, err := os.Stat(filepath.Join(targetDir, "src", "app", "shared")); os.IsNotExist(err) {
		t.Errorf("Directory 'src/app/shared' does not exist")
	}

	// And the directory "src/app/shared/utils" exists
	if _, err := os.Stat(filepath.Join(targetDir, "src", "app", "shared", "utils")); os.IsNotExist(err) {
		t.Errorf("Directory 'src/app/shared/utils' does not exist")
	}

	// And the file "src/app/shared/utils/foo.feature" exists
	if _, err := os.Stat(filepath.Join(targetDir, "src", "app", "shared", "utils", "foo.feature")); os.IsNotExist(err) {
		t.Errorf("File 'src/app/shared/utils/foo.feature' does not exist")
	}
}

func steps(keywordsAndTexts ...string) []*messages.Step {
	var result []*messages.Step
	for i := 0; i+1 < len(keywordsAndTexts); i += 2 {
		result = append(result, &messages.Step{Keyword: keywordsAndTexts[i] + " ", Text: keywordsAndTexts[i+1]})
	}
	return result
}

func tagList(names ...string) []*messages.Tag {
	var result []*messages.Tag
	for _, n := range names {
		result = append(result, &messages.Tag{Name: n})
	}
	return result
}

func assertRendered(t *testing.T, doc *messages.GherkinDocument, expected string) {
	t.Helper()
	actual := RenderFeatureDocument(doc)
	if actual != expected {
		t.Errorf("Unexpected rendering.\nExpected:\n%s\nActual:\n%s", expected, actual)
	}
}

func TestRenderFeatureDocument_feature_tags(t *testing.T) {
	// Given a feature with the tags "@Multiplication" and "@Arithmetic"
	doc := &messages.GherkinDocument{Feature: &messages.Feature{
		Name: "Multiplying two numbers",
		Tags: tagList("@Multiplication", "@Arithmetic"),
		Children: []*messages.FeatureChild{{Scenario: &messages.Scenario{
			Name:  "returns their product",
			Steps: steps("Given", "two numbers, 4 and 3.", "When", "the numbers are multiplied.", "Then", "the result is 12."),
		}}},
	}}

	// When the feature document is rendered
	// Then the tags are written on one line directly above the feature
	assertRendered(t, doc, `@Multiplication @Arithmetic
Feature: Multiplying two numbers

  Scenario: returns their product
    Given two numbers, 4 and 3.
    When the numbers are multiplied.
    Then the result is 12.

`)
}

func TestRenderFeatureDocument_rule(t *testing.T) {
	// Given a feature with a rule that contains a scenario
	doc := &messages.GherkinDocument{Feature: &messages.Feature{
		Name: "Math",
		Children: []*messages.FeatureChild{{Rule: &messages.Rule{
			Name: "Numbers subtracted",
			Children: []*messages.RuleChild{{Scenario: &messages.Scenario{
				Name:  "returns their difference",
				Steps: steps("Given", "two numbers, 7 and 2.", "Then", "the result is 5."),
			}}},
		}}},
	}}

	// When the feature document is rendered
	// Then the rule is written below the feature and its scenario is indented one level deeper
	assertRendered(t, doc, `Feature: Math

  Rule: Numbers subtracted

    Scenario: returns their difference
      Given two numbers, 7 and 2.
      Then the result is 5.

`)
}

func TestRenderFeatureDocument_rule_tags(t *testing.T) {
	// Given a feature with a rule that has the tag "@NumbersAdded"
	doc := &messages.GherkinDocument{Feature: &messages.Feature{
		Name: "Math",
		Children: []*messages.FeatureChild{{Rule: &messages.Rule{
			Name: "two numbers are added",
			Tags: tagList("@NumbersAdded"),
			Children: []*messages.RuleChild{{Scenario: &messages.Scenario{
				Name:  "returns their sum",
				Steps: steps("Given", "two numbers, 6 and 4.", "Then", "the result is 10."),
			}}},
		}}},
	}}

	// When the feature document is rendered
	// Then the tag is written directly above the rule
	assertRendered(t, doc, `Feature: Math

  @NumbersAdded
  Rule: two numbers are added

    Scenario: returns their sum
      Given two numbers, 6 and 4.
      Then the result is 10.

`)
}

func TestRenderFeatureDocument_rule_background(t *testing.T) {
	// Given a feature with a rule that has a background and a tagged scenario
	doc := &messages.GherkinDocument{Feature: &messages.Feature{
		Name: "Math",
		Children: []*messages.FeatureChild{{Rule: &messages.Rule{
			Name: "Numbers subtracted",
			Children: []*messages.RuleChild{
				{Background: &messages.Background{Steps: steps("Given", "a base value of 10.")}},
				{Scenario: &messages.Scenario{
					Name:  "subtracts from the base value",
					Tags:  tagList("@Smoke"),
					Steps: steps("When", "4 is subtracted from the base value.", "Then", "the result is 6."),
				}},
			},
		}}},
	}}

	// When the feature document is rendered
	// Then the rule's background and the scenario tag are indented one level deeper
	assertRendered(t, doc, `Feature: Math

  Rule: Numbers subtracted

    Background:
      Given a base value of 10.

    @Smoke
    Scenario: subtracts from the base value
      When 4 is subtracted from the base value.
      Then the result is 6.

`)
}

func TestRenderFeatureDocument_scenarios_before_rules(t *testing.T) {
	// Given a feature with a background, a scenario and a rule
	doc := &messages.GherkinDocument{Feature: &messages.Feature{
		Name: "Math",
		Children: []*messages.FeatureChild{
			{Background: &messages.Background{Steps: steps("Given", "a base value of 10.")}},
			{Scenario: &messages.Scenario{Name: "adds", Steps: steps("When", "5 is added.")}},
			{Rule: &messages.Rule{Name: "Subtraction", Children: []*messages.RuleChild{
				{Scenario: &messages.Scenario{Name: "subtracts", Steps: steps("When", "4 is subtracted.")}},
			}}},
		},
	}}

	// When the feature document is rendered
	// Then the children are written in the given order with the feature-level ones at the outer indentation
	assertRendered(t, doc, `Feature: Math

  Background:
    Given a base value of 10.

  Scenario: adds
    When 5 is added.

  Rule: Subtraction

    Scenario: subtracts
      When 4 is subtracted.

`)
}
