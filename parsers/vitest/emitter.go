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
	"path/filepath"
	"strings"

	messages "github.com/cucumber/messages/go/v28"
	"github.com/jmewes/slicer/utils"
)

const (
	frameDescribe = "describe"
	frameIt       = "it"
	frameBefore   = "before"
	frameAfter    = "after"
)

// frame is the intermediate representation shared between the ANTLR-driven
// visitor (see visitor.go) and the feature-document emitter below. A frame
// is a describe block: a top-level one becomes a Feature, a nested one a
// Rule.
type frame struct {
	name       string
	tags       []*messages.Tag
	background []*messages.Step
	scenarios  []*messages.Scenario
	rules      []*frame // nested describe frames
}

// hasScenarios reports whether the frame directly contains scenarios.
func (f *frame) hasScenarios() bool { return len(f.scenarios) > 0 }

// emitAll converts the visitor's top-level describes into GherkinDocuments:
// one Feature per top-level describe that contains at least one scenario.
func emitAll(v *specVisitor, path string, docs *[]*messages.GherkinDocument) {
	for _, d := range v.topLevel {
		if doc := buildFeatureDoc(d, path, v.fileBackground); doc != nil {
			*docs = append(*docs, doc)
		}
	}
}

// buildFeatureDoc builds the GherkinDocument for a top-level describe, or
// nil if neither it nor its rules contain any scenario. Gherkin requires
// Feature-level scenarios to precede Rules, so they are emitted first.
// fileBackground holds the setup steps declared outside any describe; they
// are prepended to the Feature's Background.
func buildFeatureDoc(d *frame, path string, fileBackground []*messages.Step) *messages.GherkinDocument {
	var rules []*frame
	for _, r := range d.rules {
		if r.hasScenarios() {
			rules = append(rules, r)
		}
	}
	if !d.hasScenarios() && len(rules) == 0 {
		return nil
	}

	var children []*messages.FeatureChild
	var bgSteps []*messages.Step
	bgSteps = append(bgSteps, fileBackground...)
	bgSteps = append(bgSteps, d.background...)
	if len(bgSteps) > 0 {
		children = append(children, &messages.FeatureChild{
			Background: &messages.Background{Steps: bgSteps},
		})
	}
	for _, sc := range d.scenarios {
		children = append(children, &messages.FeatureChild{Scenario: sc})
	}
	for _, r := range rules {
		children = append(children, &messages.FeatureChild{Rule: buildRule(r)})
	}

	uri := filepath.ToSlash(path) + "/" + utils.ToKebabCase(d.name)

	return &messages.GherkinDocument{
		Uri: normalizeUri(uri),
		Feature: &messages.Feature{
			Name:     d.name,
			Tags:     d.tags,
			Children: children,
		},
	}
}

func buildRule(r *frame) *messages.Rule {
	var children []*messages.RuleChild
	if len(r.background) > 0 {
		children = append(children, &messages.RuleChild{
			Background: &messages.Background{Steps: r.background},
		})
	}
	for _, sc := range r.scenarios {
		children = append(children, &messages.RuleChild{Scenario: sc})
	}
	return &messages.Rule{Name: r.name, Tags: r.tags, Children: children}
}

// stripSupportedSuffix removes one of the eight supported *.test.* /
// *.spec.* suffixes from s (case-insensitively), if present.
func stripSupportedSuffix(s string) string {
	lower := strings.ToLower(s)
	for _, suf := range SupportedExtensions() {
		if strings.HasSuffix(lower, suf) {
			return s[:len(s)-len(suf)]
		}
	}
	return s
}

func normalizeUri(path string) string {
	result := ""
	pathParts := strings.Split(path, "/")
	for i := 0; i < len(pathParts); i++ {
		pathPart := stripSupportedSuffix(pathParts[i])
		result += utils.ToKebabCase(pathPart)
		if i+1 < len(pathParts) {
			result += "/"
		}
	}
	return result
}
