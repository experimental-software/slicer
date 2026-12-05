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
	"strings"

	"github.com/antlr4-go/antlr/v4"
	messages "github.com/cucumber/messages/go/v28"
	specantlr "github.com/jmewes/slicer/parsers/vitest/antlr"
)

// tagResolver extracts Gherkin tags from the options object of a
// describe/test/it call (e.g. `{ tags: ["Smoke"] }`). A `tags` value is
// either an array literal of strings or the name of a `const` declared in the
// same file whose value is such an array literal.
type tagResolver struct {
	tokens *antlr.CommonTokenStream
	consts map[string][]string
}

func newTagResolver(tokens *antlr.CommonTokenStream) *tagResolver {
	r := &tagResolver{
		tokens: tokens,
		consts: map[string][]string{},
	}
	r.scanConsts()
	return r
}

// codeTokens returns the default-channel tokens with index in [from, to].
func (r *tagResolver) codeTokens(from, to int) []antlr.Token {
	var out []antlr.Token
	for i := from; i <= to; i++ {
		tok := r.tokens.Get(i)
		if tok == nil || tok.GetChannel() != antlr.TokenDefaultChannel || tok.GetTokenType() == antlr.TokenEOF {
			continue
		}
		out = append(out, tok)
	}
	return out
}

func isOther(tok antlr.Token, text string) bool {
	return tok.GetTokenType() == specantlr.SpecGrammarLexerOTHER && tok.GetText() == text
}

func isIdent(tok antlr.Token, text string) bool {
	return tok.GetTokenType() == specantlr.SpecGrammarLexerIDENT && (text == "" || tok.GetText() == text)
}

// parseStringArray parses `[ "a", "b" ]` starting at toks[i] (which must be
// the opening bracket). It returns the strings and the index after the
// closing bracket; ok is false if the array holds anything but strings.
func parseStringArray(toks []antlr.Token, i int) (values []string, next int, ok bool) {
	if i >= len(toks) || !isOther(toks[i], "[") {
		return nil, i, false
	}
	i++
	expectValue := true
	for i < len(toks) {
		tok := toks[i]
		switch {
		case isOther(tok, "]"):
			return values, i + 1, true
		case expectValue && tok.GetTokenType() == specantlr.SpecGrammarLexerSTRING:
			values = append(values, stripStringQuotes(tok.GetText()))
			expectValue = false
		case !expectValue && tok.GetTokenType() == specantlr.SpecGrammarLexerCOMMA:
			expectValue = true
		default:
			return nil, i, false
		}
		i++
	}
	return nil, i, false
}

// scanConsts records every `const NAME = [ "a", ... ]` declaration in the file.
func (r *tagResolver) scanConsts() {
	all := r.tokens.GetAllTokens()
	if len(all) == 0 {
		return
	}
	toks := r.codeTokens(0, len(all)-1)
	for i := 0; i+2 < len(toks); i++ {
		if !isIdent(toks[i], "const") || !isIdent(toks[i+1], "") {
			continue
		}
		name := toks[i+1].GetText()
		j := i + 2
		if j < len(toks) && isOther(toks[j], ":") { // type annotation
			for j < len(toks) && !isOther(toks[j], "=") && !isOther(toks[j], ";") {
				j++
			}
		}
		if j+1 >= len(toks) || !isOther(toks[j], "=") {
			continue
		}
		if values, _, ok := parseStringArray(toks, j+1); ok {
			r.consts[name] = append([]string{}, values...)
		}
	}
}

// tagsFromOptions inspects an options object block (`{ ... }`) and returns
// the Gherkin tags declared by its `tags` key. ok is false when the `tags`
// value cannot be resolved; blocks without a `tags` key yield no tags.
func (r *tagResolver) tagsFromOptions(b specantlr.IBlockContext) (tags []*messages.Tag, ok bool) {
	start, stop := b.GetStart(), b.GetStop()
	if start == nil || stop == nil {
		return nil, true
	}
	toks := r.codeTokens(start.GetTokenIndex()+1, stop.GetTokenIndex()-1)

	depth := 0
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		switch tok.GetTokenType() {
		case specantlr.SpecGrammarLexerLBRACE, specantlr.SpecGrammarLexerLPAREN:
			depth++
		case specantlr.SpecGrammarLexerRBRACE, specantlr.SpecGrammarLexerRPAREN:
			depth--
		}
		if isOther(tok, "[") {
			depth++
		}
		if isOther(tok, "]") {
			depth--
		}
		if depth != 0 || !isIdent(tok, "tags") {
			continue
		}

		// `{ tags }` shorthand: refers to a const named "tags".
		if i+1 >= len(toks) || toks[i+1].GetTokenType() == specantlr.SpecGrammarLexerCOMMA {
			return r.resolveName("tags")
		}
		if !isOther(toks[i+1], ":") || i+2 >= len(toks) {
			continue
		}
		value := toks[i+2]
		if isOther(value, "[") {
			values, next, parsed := parseStringArray(toks, i+2)
			if !parsed || !endsValue(toks, next) {
				return nil, false
			}
			return toTags(values), true
		}
		if isIdent(value, "") && endsValue(toks, i+3) {
			return r.resolveName(value.GetText())
		}
		return nil, false
	}
	return nil, true
}

// endsValue reports whether toks[i] terminates an object property value.
func endsValue(toks []antlr.Token, i int) bool {
	return i >= len(toks) || toks[i].GetTokenType() == specantlr.SpecGrammarLexerCOMMA
}

func (r *tagResolver) resolveName(name string) ([]*messages.Tag, bool) {
	values, found := r.consts[name]
	if !found {
		return nil, false
	}
	return toTags(values), true
}

// toTags converts tag names to Gherkin tags, prepending "@" where missing.
func toTags(names []string) []*messages.Tag {
	var tags []*messages.Tag
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if !strings.HasPrefix(n, "@") {
			n = "@" + n
		}
		tags = append(tags, &messages.Tag{Name: n})
	}
	return tags
}
