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
	"github.com/pingcap/tidb/pkg/parser/ast"
	"github.com/stretchr/testify/require"
)

func TestStartTransactionKeepsItsCharacteristics(t *testing.T) {
	for sql, expected := range map[string][3]bool{
		"BEGIN WORK":        {},
		"START TRANSACTION": {},
		"START TRANSACTION READ ONLY, WITH CONSISTENT SNAPSHOT": {true, false, true},
		"START TRANSACTION READ WRITE":                          {false, true, false},
	} {
		statement, err := parser.New().ParseOneStmt(sql, "", "")
		require.NoError(t, err, sql)
		begin := statement.(*ast.BeginStmt)
		require.Equal(t, expected, [3]bool{begin.ReadOnly, begin.ReadWrite, begin.ConsistentSnapshot}, sql)
	}
}

func TestVariableAssignmentsKeepHowTheirScopeWasWritten(t *testing.T) {
	type scope struct {
		name                                                    string
		global, persist, persistOnly, defaulted, setTransaction bool
	}
	for sql, expected := range map[string][]scope{
		"SET @@autocommit = 1, @@session.autocommit = 1, autocommit = 1, @@global.autocommit = 1": {
			{name: "autocommit", defaulted: true}, {name: "autocommit"}, {name: "autocommit"},
			{name: "autocommit", global: true},
		},
		"SET TRANSACTION READ ONLY":                              {{name: "tx_read_only", defaulted: true, setTransaction: true}},
		"SET SESSION TRANSACTION ISOLATION LEVEL READ COMMITTED": {{name: "tx_isolation", setTransaction: true}},
		"SET PERSIST a = 1, @@persist_only.b = 2":                {{name: "a", persist: true}, {name: "b", persistOnly: true}},
		"SET GLOBAL TRANSACTION READ WRITE":                      {{name: "tx_read_only", global: true, setTransaction: true}},
	} {
		statement, err := parser.New().ParseOneStmt(sql, "", "")
		require.NoError(t, err, sql)
		var actual []scope
		for _, variable := range statement.(*ast.SetStmt).Variables {
			actual = append(actual, scope{
				variable.Name, variable.IsGlobal, variable.IsPersist, variable.IsPersistOnly, variable.DefaultScope, variable.SetTransaction,
			})
		}
		require.Equal(t, expected, actual, sql)
	}
}

func TestSelectIntoKeepsTheSelectListText(t *testing.T) {
	statement, err := parser.New().ParseOneStmt("SELECT a + 1 INTO @a FROM t", "", "")
	require.NoError(t, err)
	selection := statement.(*ast.SelectStmt)
	require.Equal(t, "a + 1", selection.Fields.Fields[0].Text())
	require.Equal(t, ast.SelectIntoVars, selection.SelectIntoOpt.Tp)
}
