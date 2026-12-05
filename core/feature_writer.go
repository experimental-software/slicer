package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	messages "github.com/cucumber/messages/go/v28"
)

func CalculateFeaturePath(originalUri string) string {
	originalUri = filepath.ToSlash(originalUri)
	parts := strings.Split(originalUri, "/")
	var beforeParts []string
	var afterParts []string
	foundSpec := false
	for _, part := range parts {
		if strings.HasSuffix(part, ".spec.ts") {
			foundSpec = true
			continue
		}
		if foundSpec {
			afterParts = append(afterParts, part)
		} else {
			beforeParts = append(beforeParts, part)
		}
	}
	result := strings.Join(beforeParts, "/")
	if len(afterParts) > 0 {
		if result != "" {
			result += "/"
		}
		result += strings.Join(afterParts, ".")
	}
	return result
}

func WriteFeatureFiles(docs []*messages.GherkinDocument, targetDir string) error {
	if targetDir == "" {
		return fmt.Errorf("target parameter is required")
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}

	for _, doc := range docs {
		if doc == nil {
			continue
		}

		uri := CalculateFeaturePath(doc.Uri)
		relativeDir, baseName := featureFilePathPartsFromURI(uri)
		baseName = sanitizeFeatureFileBaseName(baseName)

		featurePath := filepath.Join(targetDir, filepath.FromSlash(relativeDir), baseName+".feature")

		if err := os.MkdirAll(filepath.Dir(featurePath), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(featurePath, []byte(RenderFeatureDocument(doc)), 0o644); err != nil {
			return err
		}
	}

	return nil
}

// sanitizeFeatureFileBaseName returns a filesystem-safe base name for a feature
// file by replacing whitespace characters with underscores.
func sanitizeFeatureFileBaseName(name string) string {
	return strings.ReplaceAll(name, " ", "_")
}

// featureFilePathPartsFromURI splits a slash-separated feature URI into the
// relative directory and the base name (the last segment).
func featureFilePathPartsFromURI(uri string) (string, string) {
	idx := strings.LastIndex(uri, "/")
	if idx < 0 {
		return "", uri
	}
	return uri[:idx], uri[idx+1:]
}

// RenderFeatureDocument renders a GherkinDocument as the text of a ".feature"
// file. It supports Feature tags, Backgrounds, Rules (with tags and their own
// Background) and Scenarios (with tags).
func RenderFeatureDocument(doc *messages.GherkinDocument) string {
	if doc == nil || doc.Feature == nil {
		return ""
	}

	var b strings.Builder
	writeTagLine(&b, doc.Feature.Tags, "")
	b.WriteString("Feature: ")
	b.WriteString(doc.Feature.Name)
	b.WriteString("\n")

	for _, child := range doc.Feature.Children {
		if child == nil {
			continue
		}
		if child.Background != nil {
			writeBackground(&b, child.Background, "  ")
		}
		if child.Scenario != nil {
			writeScenario(&b, child.Scenario, "  ")
		}
		if child.Rule != nil {
			writeRule(&b, child.Rule, "  ")
		}
	}

	b.WriteString("\n")

	return b.String()
}

func writeRule(b *strings.Builder, rule *messages.Rule, indent string) {
	b.WriteString("\n")
	writeTagLine(b, rule.Tags, indent)
	b.WriteString(indent)
	b.WriteString("Rule: ")
	b.WriteString(rule.Name)
	b.WriteString("\n")
	for _, child := range rule.Children {
		if child == nil {
			continue
		}
		if child.Background != nil {
			writeBackground(b, child.Background, indent+"  ")
		}
		if child.Scenario != nil {
			writeScenario(b, child.Scenario, indent+"  ")
		}
	}
}

func writeBackground(b *strings.Builder, bg *messages.Background, indent string) {
	b.WriteString("\n")
	b.WriteString(indent)
	b.WriteString("Background:\n")
	writeSteps(b, bg.Steps, indent+"  ")
}

func writeScenario(b *strings.Builder, sc *messages.Scenario, indent string) {
	b.WriteString("\n")
	writeTagLine(b, sc.Tags, indent)
	b.WriteString(indent)
	b.WriteString("Scenario: ")
	b.WriteString(sc.Name)
	b.WriteString("\n")
	writeSteps(b, sc.Steps, indent+"  ")
}

func writeSteps(b *strings.Builder, steps []*messages.Step, indent string) {
	for _, step := range steps {
		if step == nil {
			continue
		}
		b.WriteString(indent)
		b.WriteString(strings.TrimSpace(step.Keyword))
		b.WriteString(" ")
		b.WriteString(step.Text)
		b.WriteString("\n")
	}
}

// writeTagLine writes the tags on a single line (nothing if there are none).
func writeTagLine(b *strings.Builder, tags []*messages.Tag, indent string) {
	var names []string
	for _, tag := range tags {
		if tag == nil {
			continue
		}
		names = append(names, tag.Name)
	}
	if len(names) == 0 {
		return
	}
	b.WriteString(indent)
	b.WriteString(strings.Join(names, " "))
	b.WriteString("\n")
}
