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
	_ "github.com/pingcap/tidb/pkg/parser/test_driver"
	"github.com/stretchr/testify/require"
)

func TestValuesAsMarkersLeaveNoValue(t *testing.T) {
	flags := format.DefaultRestoreFlags | format.RestoreValuesAsMarkers | format.RestoreFoldValueLists
	for sql, expected := range map[string]string{
		"SELECT a FROM t WHERE b = 'x' AND c IN (1, 2)":                  "SELECT `a` FROM `t` WHERE `b`=? AND `c` IN (...)",
		"SELECT a FROM t INTO OUTFILE '/tmp/x' FIELDS TERMINATED BY ','": "SELECT `a` FROM `t` INTO OUTFILE ? FIELDS TERMINATED BY ?",
		"CREATE USER 'app' IDENTIFIED BY 'secret'":                       "CREATE USER `app`@`%` IDENTIFIED BY ?",
		"CREATE TABLE t (a VARCHAR(255) COMMENT 'note') COMMENT 'x'":     "CREATE TABLE `t` (`a` VARCHAR(255) COMMENT ?) COMMENT = ?",
		"KILL QUERY 42":             "KILL QUERY ?",
		"EXPLAIN FOR CONNECTION 42": "EXPLAIN FORMAT = ? FOR CONNECTION ?",
		"SHOW PROFILE FOR QUERY 7":  "SHOW PROFILE FOR QUERY ?",
		"SELECT /*+ SET_VAR(sql_mode = 'ANSI') MAX_EXECUTION_TIME(10) */ 1": "SELECT /*+ SET_VAR(sql_mode = 'ANSI') MAX_EXECUTION_TIME(10)*/ ?",
	} {
		statement, err := parser.New().ParseOneStmt(sql, "", "")
		require.NoError(t, err, sql)
		var restored strings.Builder
		require.NoError(t, statement.Restore(format.NewRestoreCtx(flags, &restored)), sql)
		require.Equal(t, expected, restored.String(), sql)
	}
}
