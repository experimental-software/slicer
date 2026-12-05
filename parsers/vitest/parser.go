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
	"os"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	messages "github.com/cucumber/messages/go/v28"
	specantlr "github.com/jmewes/slicer/parsers/vitest/antlr"
)

// SupportedExtensions lists the file suffixes this parser handles when
// walking a directory of source files.
func SupportedExtensions() []string {
	return []string{
		".test.ts", ".test.tsx", ".test.js", ".test.jsx",
		".spec.ts", ".spec.tsx", ".spec.js", ".spec.jsx",
	}
}

// collectingErrorListener records ANTLR syntax errors so that ParseSpecFile
// can preserve the "return whatever we managed to parse, even on error"
// contract that `cmd/rev.go` relies on.
type collectingErrorListener struct {
	*antlr.DefaultErrorListener
	errs []string
}

func (l *collectingErrorListener) SyntaxError(_ antlr.Recognizer, _ interface{}, line, col int, msg string, _ antlr.RecognitionException) {
	l.errs = append(l.errs, fmt.Sprintf("line %d:%d %s", line, col, msg))
}

// ParseSpecFile reads a Vitest spec/test file and converts its
// describe/it/test/beforeEach/beforeAll structure into GherkinDocuments: each
// top-level describe becomes a Feature, nested describes become Rules. Unless
// relaxed is set, the first structure violation aborts with an error and no
// documents; in relaxed mode offending elements are skipped. It
// uses an ANTLR-generated parser (see parsers/vitest/antlr/SpecGrammar.g4)
// driving a small tree visitor that emits a *frame tree, which the emitter
// turns into GherkinDocuments.
func ParseSpecFile(path string, relaxed bool) ([]*messages.GherkinDocument, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	input := antlr.NewInputStream(string(data))
	lexer := specantlr.NewSpecGrammarLexer(input)
	lexer.RemoveErrorListeners()
	lexErrs := &collectingErrorListener{DefaultErrorListener: antlr.NewDefaultErrorListener()}
	lexer.AddErrorListener(lexErrs)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := specantlr.NewSpecGrammarParser(tokens)
	parser.RemoveErrorListeners()
	parseErrs := &collectingErrorListener{DefaultErrorListener: antlr.NewDefaultErrorListener()}
	parser.AddErrorListener(parseErrs)

	tree := parser.Program()

	visitor := &specVisitor{
		path:        path,
		tokens:      tokens,
		tags:        newTagResolver(tokens),
		relaxedMode: relaxed,
	}
	visitor.visitProgram(tree)
	if visitor.err != nil {
		// A structure violation in strict mode: no documents at all.
		return nil, visitor.err
	}

	var docs []*messages.GherkinDocument
	emitAll(visitor, path, &docs)

	if errs := append(append([]string{}, lexErrs.errs...), parseErrs.errs...); len(errs) > 0 {
		return docs, fmt.Errorf("parse errors in %s: %s", path, strings.Join(errs, "; "))
	}
	return docs, nil
}
