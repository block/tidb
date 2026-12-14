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

package parser

import (
	"strings"

	"github.com/pingcap/tidb/pkg/parser/mysql"
)

// Tokens that the scanner returns only while tokenizing, never to the parser.
const (
	commentToken           = -1
	executableCommentToken = -2
)

// TokenKind classifies a token for readers that do not parse.
type TokenKind uint8

const (
	// TokenWord is a keyword, a name or a variable.
	TokenWord TokenKind = iota
	// TokenValue is a literal value.
	TokenValue
	// TokenSymbol is an operator or punctuation.
	TokenSymbol
	// TokenComment is a comment that MySQL ignores.
	TokenComment
	// TokenHint is an optimizer hint comment in a place where MySQL reads hints.
	TokenHint
	// TokenExecutableCommentDelimiter is the /*! that opens, or the */ that closes, a comment MySQL reads as code.
	TokenExecutableCommentDelimiter
)

// Token is one token of SQL text, as the parser reads it.
type Token struct {
	Kind TokenKind
	// Offset and End delimit the token's text in the SQL.
	Offset int
	End    int
	// Text is the token as the parser reads it: a quoted name or string without its quotes or escapes.
	Text string
}

// Tokenize splits sql into tokens as the parser reads it under mode, with comments. The text of an executable
// comment (/*! ... */) is read as code, between its delimiters. It stops at the first error.
func Tokenize(sql string, mode mysql.SQLMode) ([]Token, error) {
	scanner := NewScanner(sql)
	scanner.SetSQLMode(mode)
	scanner.EnableWindowFunc(true)
	scanner.keepComments = true
	var tokens []Token
	for {
		var symbol yySymType
		tok := scanner.Lex(&symbol)
		if tok == 0 {
			break
		}
		end := scanner.r.pos().Offset
		tokens = append(tokens, Token{Kind: kindOf(tok, sql[symbol.offset:end]), Offset: symbol.offset, End: end, Text: textOf(tok, symbol, sql[symbol.offset:end])})
	}
	if _, errs := scanner.Errors(); len(errs) > 0 {
		return tokens, errs[0]
	}
	return tokens, nil
}

func kindOf(tok int, text string) TokenKind {
	switch tok {
	case commentToken:
		return TokenComment
	case executableCommentToken:
		return TokenExecutableCommentDelimiter
	case hintComment:
		return TokenHint
	case stringLit, intLit, decLit, floatLit, hexLit, bitLit:
		return TokenValue
	case identifier, underscoreCS, singleAtIdentifier, doubleAtIdentifier:
		return TokenWord
	}
	if first := text[0]; first == '_' || first == '`' || first == '$' || first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z' || first >= 0x80 {
		return TokenWord
	}
	return TokenSymbol
}

// textOf returns what the scanner read a token as, or its text for a token that the scanner reads nothing for.
func textOf(tok int, symbol yySymType, text string) string {
	switch {
	case symbol.ident == "":
		return text
	case tok == singleAtIdentifier:
		return "@" + symbol.ident
	}
	return symbol.ident
}

// unreadHints returns the hints of a hint comment with one space wherever whitespace separates their tokens,
// so that spacing does not tell hints apart, or as written when they cannot be read as tokens.
func unreadHints(comment string, mode mysql.SQLMode) string {
	hints := strings.TrimSuffix(strings.TrimPrefix(comment, "/*+"), "*/")
	tokens, err := Tokenize(hints, mode)
	if err != nil {
		return strings.TrimSpace(hints)
	}
	var spaced strings.Builder
	for i, token := range tokens {
		if i > 0 && token.Offset > tokens[i-1].End {
			spaced.WriteByte(' ')
		}
		spaced.WriteString(hints[token.Offset:token.End])
	}
	return spaced.String()
}
