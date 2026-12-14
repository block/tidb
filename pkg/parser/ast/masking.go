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

package ast

import (
	"strings"

	"github.com/pingcap/tidb/pkg/parser/format"
	"github.com/pingcap/tidb/pkg/parser/opcode"
)

// isMaskedValue reports whether ctx prints expr as one "?": a literal value, or a sign before one.
func isMaskedValue(ctx *format.RestoreCtx, expr ExprNode) bool {
	if !ctx.Flags.HasValuesAsMarkersFlag() {
		return false
	}
	switch expr := expr.(type) {
	case ValueExpr:
		return true
	case *UnaryOperationExpr:
		_, value := expr.V.(ValueExpr)
		return value && (expr.Op == opcode.Minus || expr.Op == opcode.Plus)
	}
	return false
}

// foldsValues reports whether ctx prints a list that holds only values as "(...)".
func foldsValues(ctx *format.RestoreCtx, list []ExprNode) bool {
	if !ctx.Flags.HasFoldValueListsFlag() || len(list) == 0 {
		return false
	}
	for _, expr := range list {
		if !isMaskedValue(ctx, expr) {
			return false
		}
	}
	return true
}

// foldsRows reports whether ctx prints VALUES rows that hold only values as "(...)".
func foldsRows(ctx *format.RestoreCtx, rows [][]ExprNode) bool {
	if len(rows) == 0 {
		return false
	}
	for _, row := range rows {
		if !foldsValues(ctx, row) {
			return false
		}
	}
	return true
}

// isCountStar reports whether ctx prints count as COUNT(*), which the parser reads as COUNT(1).
func isCountStar(ctx *format.RestoreCtx, count *AggregateFuncExpr) bool {
	if !ctx.Flags.HasValuesAsMarkersFlag() || count.Distinct || len(count.Args) != 1 || !strings.EqualFold(count.F, AggFuncCount) {
		return false
	}
	one, ok := count.Args[0].(ValueExpr)
	return ok && one.GetValue() == int64(1)
}
