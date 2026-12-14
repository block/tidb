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
	"strings"
	"testing"

	"github.com/pingcap/tidb/pkg/parser"
	"github.com/pingcap/tidb/pkg/parser/format"
	"github.com/stretchr/testify/require"
)

func TestHintCommentsThatAreNotReadInFullRestoreAsWritten(t *testing.T) {
	for _, test := range []struct {
		sql      string
		expected string
	}{
		{sql: "SELECT /*+ NO_INDEX(t) */ 1", expected: "SELECT /*+ NO_INDEX(t) */ 1"},
		{sql: "SELECT /*+\n  NO_INDEX(t   'a  b')\t*/ 1", expected: "SELECT /*+ NO_INDEX(t 'a  b') */ 1"},
		{sql: "SELECT /*+ MAX_EXECUTION_TIME(1.5) */ 1", expected: "SELECT /*+ MAX_EXECUTION_TIME(1.5) */ 1"},
		{sql: "SELECT /*+ MAX_EXECUTION_TIME(1000) NO_ICP(t) */ 1", expected: "SELECT /*+ MAX_EXECUTION_TIME(1000) NO_ICP(t) */ 1"},
		{sql: "INSERT /*+ NO_ICP(t) */ INTO t VALUES (1)", expected: "INSERT /*+ NO_ICP(t) */ INTO `t` VALUES (1)"},
		{sql: "UPDATE /*+ NO_ICP(t) */ t SET a = 1", expected: "UPDATE /*+ NO_ICP(t) */ `t` SET `a`=1"},
		{sql: "DELETE /*+ NO_ICP(t) */ FROM t", expected: "DELETE /*+ NO_ICP(t) */ FROM `t`"},
		{sql: "SELECT /*+ MAX_EXECUTION_TIME(1000) */ 1", expected: "SELECT /*+ MAX_EXECUTION_TIME(1000)*/ 1"},
		{sql: "SELECT /*+ */ 1", expected: "SELECT 1"},
	} {
		statement, err := parser.New().ParseOneStmt(test.sql, "", "")
		require.NoError(t, err, test.sql)
		var restored strings.Builder
		require.NoError(t, statement.Restore(format.NewRestoreCtx(format.DefaultRestoreFlags, &restored)))
		require.Equal(t, test.expected, restored.String(), test.sql)
		restored.Reset()
		require.NoError(t, statement.Restore(format.NewRestoreCtx(format.DefaultRestoreFlags|format.RestoreWithoutHints, &restored)))
		require.NotContains(t, restored.String(), "/*+", test.sql)
	}
}
