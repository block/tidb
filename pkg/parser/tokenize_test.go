// Copyright 2026 PingCAP, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// See the License for the specific language governing permissions and
// limitations under the License.

package parser_test

import (
	"testing"

	"github.com/pingcap/tidb/pkg/parser"
	"github.com/pingcap/tidb/pkg/parser/mysql"
	"github.com/stretchr/testify/require"
)

type token struct {
	kind    parser.TokenKind
	written string
	text    string
}

func tokensOf(t *testing.T, sql string, mode mysql.SQLMode) ([]token, error) {
	t.Helper()
	read, err := parser.Tokenize(sql, mode)
	tokens := make([]token, 0, len(read))
	for _, tok := range read {
		tokens = append(tokens, token{kind: tok.Kind, written: sql[tok.Offset:tok.End], text: tok.Text})
	}
	return tokens, err
}

func TestTokenizeReadsTokensAsTheParserDoes(t *testing.T) {
	for _, test := range []struct {
		sql      string
		mode     mysql.SQLMode
		expected []token
	}{
		{sql: "SELECT `a``b`, 'it''s', 1.5", expected: []token{
			{parser.TokenWord, "SELECT", "SELECT"}, {parser.TokenWord, "`a``b`", "a`b"}, {parser.TokenSymbol, ",", ","},
			{parser.TokenValue, "'it''s'", "it's"}, {parser.TokenSymbol, ",", ","}, {parser.TokenValue, "1.5", "1.5"},
		}},
		{sql: "SET @v := @@session.x, @`w x` = 1", expected: []token{
			{parser.TokenWord, "SET", "SET"}, {parser.TokenWord, "@v", "@v"}, {parser.TokenSymbol, ":=", ":="},
			{parser.TokenWord, "@@session.x", "@@session.x"}, {parser.TokenSymbol, ",", ","}, {parser.TokenWord, "@`w x`", "@w x"},
			{parser.TokenSymbol, "=", "="}, {parser.TokenValue, "1", "1"},
		}},
		{sql: "1 /* a */ -- b\n# c\n--1", expected: []token{
			{parser.TokenValue, "1", "1"}, {parser.TokenComment, "/* a */", "/* a */"}, {parser.TokenComment, "-- b", "-- b"},
			{parser.TokenComment, "# c", "# c"}, {parser.TokenSymbol, "-", "-"}, {parser.TokenSymbol, "-", "-"}, {parser.TokenValue, "1", "1"},
		}},
		{sql: "SELECT /*+ NO_ICP(t) */ /*+ BKA(t) */ 1", expected: []token{
			{parser.TokenWord, "SELECT", "SELECT"}, {parser.TokenHint, "/*+ NO_ICP(t) */", "/*+ NO_ICP(t) */"},
			{parser.TokenComment, "/*+ BKA(t) */", "/*+ BKA(t) */"}, {parser.TokenValue, "1", "1"},
		}},
		{sql: "/*!80000 SELECT */ 1", expected: []token{
			{parser.TokenExecutableCommentDelimiter, "/*!80000", "/*!80000"}, {parser.TokenWord, "SELECT", "SELECT"},
			{parser.TokenExecutableCommentDelimiter, "*/", "*/"}, {parser.TokenValue, "1", "1"},
		}},
		{sql: `"a\"`, mode: mysql.ModeANSIQuotes, expected: []token{{parser.TokenWord, `"a\"`, `a\`}}},
	} {
		tokens, err := tokensOf(t, test.sql, test.mode)
		require.NoError(t, err, test.sql)
		require.Equal(t, test.expected, tokens, test.sql)
	}
}

func TestTokenizeReturnsTheTokensBeforeAnError(t *testing.T) {
	tokens, err := tokensOf(t, "SELECT 1 /* open", 0)
	require.Error(t, err)
	require.Equal(t, []token{
		{parser.TokenWord, "SELECT", "SELECT"}, {parser.TokenValue, "1", "1"}, {parser.TokenComment, "/* open", "/* open"},
	}, tokens)
}
