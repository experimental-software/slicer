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
	"fmt"
	"regexp"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	messages "github.com/cucumber/messages/go/v28"
	specantlr "github.com/jmewes/slicer/parsers/vitest/antlr"
)

// normalizeScenarioTitle strips a leading "should " prefix (case-insensitive).
func normalizeScenarioTitle(title string) string {
	if strings.HasPrefix(strings.ToLower(title), "should ") {
		return title[len("should "):]
	}
	return title
}

// maxDescribeDepth is the deepest supported describe nesting: a top-level
// describe (Feature) containing nested describes (Rules).
const maxDescribeDepth = 2

var stepCommentRe = regexp.MustCompile(`(?i)^\s*//\s*(given|when|then|and|but)\s+(.+)$`)

// matchStepComment returns the keyword (e.g. "Given ") and the remainder text
// if line matches a Gherkin step comment, otherwise ok is false.
func matchStepComment(line string) (keyword, text string, ok bool) {
	m := stepCommentRe.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	kw := strings.ToUpper(m[1][:1]) + strings.ToLower(m[1][1:])
	return kw + " ", strings.TrimSpace(m[2]), true
}

// specVisitor walks the ANTLR parse tree of a Vitest-style spec file and
// builds a tree of *frame values: one frame per top-level describe (a
// Feature), with nested describes as child frames (Rules). Modifier chains
// (`.skip` / `.only` / `.todo` / `.each` / `.for`) are recognized by the
// grammar but ignored here: they do not change the mapping to Gherkin.
//
// Structures that cannot be mapped (a test outside any describe, describes
// nested more than two levels deep, unresolvable tags) are violations: in
// strict mode (relaxedMode == false) the first one is recorded in err and
// the walk stops; in relaxed mode the offending element is skipped.
type specVisitor struct {
	path           string
	tokens         *antlr.CommonTokenStream
	tags           *tagResolver
	relaxedMode    bool
	topLevel       []*frame
	describeStack  []*frame
	fileBackground []*messages.Step
	err            error
}

// violation records a structure violation at the given line. In relaxed
// mode it is silently ignored (the caller skips the offending element).
func (v *specVisitor) violation(line int, format string, args ...interface{}) {
	if v.relaxedMode || v.err != nil {
		return
	}
	v.err = fmt.Errorf("%s:%d: %s", v.path, line, fmt.Sprintf(format, args...))
}

// visitProgram is the entry point: it walks every top-level element of the
// program rule.
func (v *specVisitor) visitProgram(ctx specantlr.IProgramContext) {
	for _, el := range ctx.AllElement() {
		v.visitElement(el)
	}
}

// visitElement dispatches on the kind of element (suite, block, or filler)
// and recurses into structural nodes so we discover nested suites regardless
// of the exact surface syntax.
func (v *specVisitor) visitElement(el specantlr.IElementContext) {
	if el == nil || v.err != nil {
		return
	}
	if s := el.Suite(); s != nil {
		v.visitSuite(s)
		return
	}
	if b := el.Block(); b != nil {
		v.visitBlock(b)
	}
}

// visitBlock walks the children of a `{ ... }` block, allowing us to reach
// suites nested inside stray braces (e.g. IIFE wrappers, arrow-function
// bodies used as filler).
func (v *specVisitor) visitBlock(b specantlr.IBlockContext) {
	for _, el := range b.AllElement() {
		v.visitElement(el)
	}
}

// visitSuite handles a describe/it/test/beforeEach/beforeAll/afterEach/
// afterAll call: it opens the appropriate frame, walks its callback block
// for nested suites, and then closes the frame. Modifier chains
// (`suiteKeyword modifier*`) are intentionally not inspected.
func (v *specVisitor) visitSuite(s specantlr.ISuiteContext) {
	kw := suiteKind(s.SuiteKeyword())
	if kw == "" {
		return
	}

	name, body, options := analyzeArgs(s.AllSuiteArg())
	line := s.GetStart().GetLine()

	switch kw {
	case frameDescribe:
		if name == "" {
			// Without a name we cannot build a Feature or Rule — still walk
			// the body so nested suites are discovered.
			if body != nil {
				v.visitBlock(body)
			}
			return
		}
		if len(v.describeStack) >= maxDescribeDepth {
			v.violation(line, "describe %q is nested more than %d levels deep", name, maxDescribeDepth)
			return
		}
		tags, ok := v.resolveTags(options)
		if !ok {
			v.violation(line, "describe %q has tags that cannot be resolved", name)
			return
		}
		fr := &frame{name: name, tags: tags}
		parent := v.enclosingDescribe()
		v.describeStack = append(v.describeStack, fr)
		if body != nil {
			v.visitBlock(body)
		}
		v.describeStack = v.describeStack[:len(v.describeStack)-1]
		if parent == nil {
			v.topLevel = append(v.topLevel, fr)
		} else {
			parent.rules = append(parent.rules, fr)
		}

	case frameIt:
		if name == "" {
			return
		}
		enclosing := v.enclosingDescribe()
		if enclosing == nil {
			v.violation(line, "test %q has no enclosing describe", name)
			return
		}
		tags, ok := v.resolveTags(options)
		if !ok {
			v.violation(line, "test %q has tags that cannot be resolved", name)
			return
		}
		steps := v.stepsFromBlock(body)
		if len(steps) == 0 && !v.relaxed() {
			return
		}
		enclosing.scenarios = append(enclosing.scenarios, &messages.Scenario{
			Name:  normalizeScenarioTitle(name),
			Tags:  tags,
			Steps: steps,
		})

	case frameBefore:
		var bgSteps []*messages.Step
		for _, st := range v.stepsFromBlock(body) {
			kw := strings.TrimRight(st.Keyword, " ")
			if strings.EqualFold(kw, "given") || strings.EqualFold(kw, "and") {
				bgSteps = append(bgSteps, st)
			}
		}
		if enclosing := v.enclosingDescribe(); enclosing != nil {
			enclosing.background = append(enclosing.background, bgSteps...)
		} else {
			v.fileBackground = append(v.fileBackground, bgSteps...)
		}

	case frameAfter:
		// afterEach/afterAll bodies are recognized but their steps are
		// discarded — they produce no Gherkin output.
	}
}

// resolveTags collects the tags of all options objects of a suite call.
func (v *specVisitor) resolveTags(options []specantlr.IBlockContext) ([]*messages.Tag, bool) {
	var all []*messages.Tag
	for _, o := range options {
		tags, ok := v.tags.tagsFromOptions(o)
		if !ok {
			return nil, false
		}
		all = append(all, tags...)
	}
	return all, true
}

// relaxed reports whether the caller enabled relaxed mode (scenarios without
// Gherkin step comments are still emitted).
func (v *specVisitor) relaxed() bool { return v.relaxedMode }

// enclosingDescribe returns the nearest open describe frame, or nil.
func (v *specVisitor) enclosingDescribe() *frame {
	if len(v.describeStack) == 0 {
		return nil
	}
	return v.describeStack[len(v.describeStack)-1]
}

// stepsFromBlock scans hidden-channel comment tokens that fall inside the
// given block's token range and turns each matching Gherkin comment
// (`// Given ...`, `// When ...`, ...) into a *messages.Step.
func (v *specVisitor) stepsFromBlock(b specantlr.IBlockContext) []*messages.Step {
	if b == nil || v.tokens == nil {
		return nil
	}
	start := b.GetStart()
	stop := b.GetStop()
	if start == nil || stop == nil {
		return nil
	}
	from := start.GetTokenIndex()
	to := stop.GetTokenIndex()
	if from < 0 || to < from {
		return nil
	}

	var steps []*messages.Step
	for i := from; i <= to; i++ {
		tok := v.tokens.Get(i)
		if tok == nil {
			continue
		}
		if tok.GetChannel() != antlr.TokenHiddenChannel {
			continue
		}
		if tok.GetTokenType() != specantlr.SpecGrammarLexerLINE_COMMENT {
			continue
		}
		if kw, txt, ok := matchStepComment(tok.GetText()); ok {
			steps = append(steps, &messages.Step{Keyword: kw, Text: txt})
		}
	}
	return steps
}

// suiteKind maps a suiteKeyword parse node to the internal frame kind used
// by the emitter.
func suiteKind(k specantlr.ISuiteKeywordContext) string {
	if k == nil {
		return ""
	}
	if k.DESCRIBE() != nil {
		return frameDescribe
	}
	if k.IT() != nil || k.TEST() != nil {
		return frameIt
	}
	if k.BEFOREEACH() != nil || k.BEFOREALL() != nil {
		return frameBefore
	}
	if k.AFTEREACH() != nil || k.AFTERALL() != nil {
		return frameAfter
	}
	return ""
}

// analyzeArgs returns the first string-literal argument (with quotes
// stripped), the callback body block and the options object blocks of a
// suite call. A block directly following a comma is an options object
// (`{ tags: [...] }`); any other block is the callback body (it follows the
// arrow `=>` or the parameter list of a `function`).
func analyzeArgs(args []specantlr.ISuiteArgContext) (name string, body specantlr.IBlockContext, options []specantlr.IBlockContext) {
	afterComma := false
	for _, a := range args {
		if a == nil {
			continue
		}
		if name == "" {
			if s := a.STRING(); s != nil {
				name = stripStringQuotes(s.GetText())
			}
		}
		if b := a.Block(); b != nil {
			if afterComma {
				options = append(options, b)
			} else if body == nil {
				body = b
			}
		}
		afterComma = false
		if f := a.ArgFillerToken(); f != nil && f.COMMA() != nil {
			afterComma = true
		}
	}
	return name, body, options
}

// stripStringQuotes removes the surrounding quotes (single, double, or
// backtick) from a raw STRING token's text and unescapes the common
// backslash-escape sequences we care about.
func stripStringQuotes(raw string) string {
	if len(raw) < 2 {
		return raw
	}
	q := raw[0]
	if q != '\'' && q != '"' && q != '`' {
		return raw
	}
	if raw[len(raw)-1] != q {
		return raw
	}
	inner := raw[1 : len(raw)-1]
	// Minimal unescape: only the escaped-quote / backslash pair, which is all
	// the current test data exercises.
	inner = strings.ReplaceAll(inner, "\\"+string(q), string(q))
	inner = strings.ReplaceAll(inner, "\\\\", "\\")
	return inner
}
