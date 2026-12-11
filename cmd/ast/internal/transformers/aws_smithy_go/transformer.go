// Package awssmithygo contains AST rules for removing smithy tracing usage.
package awssmithygo

import (
	"go/ast"
	"go/token"

	"github.com/omilevskyi/go/ast/internal/transformer"
)

// Transformer removes supported github.com/aws/smithy-go/tracing constructs.
type Transformer struct{}

// New returns a smithy tracing transformer.
func New() *Transformer {
	return &Transformer{}
}

// Name returns a stable transformer identifier.
func (t *Transformer) Name() string {
	return "aws-smithy-go"
}

// Transform removes supported tracing statements from the AST.
func (t *Transformer) Transform(file *ast.File, _ *token.FileSet, ctx transformer.Context) (bool, error) {
	changed := false
	if ctx.TracingAlias != "" {
		fileChanged := filterDecls(file, ctx.TracingAlias)
		changed = changed || fileChanged

		ast.Inspect(file, func(n ast.Node) bool {
			switch block := n.(type) {
			case *ast.BlockStmt:
				newList, blockChanged := filterStatements(block.List, ctx.TracingAlias)
				if blockChanged {
					block.List = newList
					changed = true
				}
			case *ast.CaseClause:
				newBody, bodyChanged := filterStatements(block.Body, ctx.TracingAlias)
				if bodyChanged {
					block.Body = newBody
					changed = true
				}
			case *ast.CommClause:
				newBody, bodyChanged := filterStatements(block.Body, ctx.TracingAlias)
				if bodyChanged {
					block.Body = newBody
					changed = true
				}
			case *ast.Field:
				if replaceTracingTypesInField(block, ctx.TracingAlias) {
					changed = true
				}
			}
			return true
		})
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch block := n.(type) {
		case *ast.BlockStmt:
			if rewriteUnusedStreamLengthBindings(block.List) {
				changed = true
			}
		case *ast.CaseClause:
			if rewriteUnusedStreamLengthBindings(block.Body) {
				changed = true
			}
		case *ast.CommClause:
			if rewriteUnusedStreamLengthBindings(block.Body) {
				changed = true
			}
		}
		return true
	})

	return changed, nil
}

func filterStatements(stmts []ast.Stmt, tracingAlias string) ([]ast.Stmt, bool) {
	filtered := make([]ast.Stmt, 0, len(stmts))
	changed := false

	for _, stmt := range stmts {
		switch {
		case isTracingAssign(stmt, tracingAlias):
			if rewriteTracingAssignPreservingContext(stmt, tracingAlias) {
				changed = true
				filtered = append(filtered, stmt)
				continue
			}
			changed = true
			continue
		case isSpanEndCallStmt(stmt):
			changed = true
			continue
		case isDeferSpanEnd(stmt):
			changed = true
			continue
		case isSpanSetPropertyCallStmt(stmt):
			changed = true
			continue
		case isSpanSetStatusCallStmt(stmt):
			changed = true
			continue
		case isAssignNopTracerProvider(stmt, tracingAlias):
			rewriteAssignToEmptyStruct(stmt)
			changed = true
			filtered = append(filtered, stmt)
			continue
		default:
			filtered = append(filtered, stmt)
		}
	}

	return filtered, changed
}

func isTracingAssign(stmt ast.Stmt, tracingAlias string) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok {
		return false
	}
	if assign.Tok != token.DEFINE && assign.Tok != token.ASSIGN {
		return false
	}
	if len(assign.Rhs) != 1 {
		return false
	}

	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return false
	}

	if isCallToPackageMethod(call, tracingAlias, "StartSpan") && hasIdent(assign.Lhs, "span") {
		return true
	}
	if isCallToPackageMethod(call, tracingAlias, "GetSpan") && hasIdent(assign.Lhs, "span") {
		return true
	}
	if isCallToPackageMethod(call, tracingAlias, "PopSpan") && hasIdent(assign.Lhs, "span") {
		return true
	}
	if isCallToPackageMethod(call, tracingAlias, "WithOperationTracer") {
		return true
	}
	if isSelectorCall(call, "tracer", "StartSpan") && hasIdent(assign.Lhs, "span") {
		return true
	}
	if isAssignToOperationTracer(assign, call) {
		return true
	}
	if isAssignToSpanName(assign, call) {
		return true
	}
	return false
}

func isSpanEndCallStmt(stmt ast.Stmt) bool {
	exprStmt, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	return isSpanEndCall(call)
}

func isDeferSpanEnd(stmt ast.Stmt) bool {
	deferStmt, ok := stmt.(*ast.DeferStmt)
	if !ok {
		return false
	}
	return isSpanEndCall(deferStmt.Call)
}

func isSpanSetPropertyCallStmt(stmt ast.Stmt) bool {
	exprStmt, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	return isSpanSetPropertyCall(call)
}

func isSpanSetStatusCallStmt(stmt ast.Stmt) bool {
	exprStmt, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := exprStmt.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	return isSpanSetStatusCall(call)
}

func isSpanEndCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	if len(call.Args) != 0 {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return recv.Name == "span" && selector.Sel.Name == "End"
}

func isSpanSetPropertyCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return recv.Name == "span" && selector.Sel.Name == "SetProperty"
}

func isSpanSetStatusCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return recv.Name == "span" && selector.Sel.Name == "SetStatus"
}

func hasIdent(exprs []ast.Expr, name string) bool {
	for _, expr := range exprs {
		ident, ok := expr.(*ast.Ident)
		if ok && ident.Name == name {
			return true
		}
	}
	return false
}

func isCallToPackageMethod(call *ast.CallExpr, pkgAlias, method string) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkgIdent, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkgIdent.Name == pkgAlias && selector.Sel.Name == method
}

func isSelectorCall(call *ast.CallExpr, recvName, method string) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	return recv.Name == recvName && selector.Sel.Name == method
}

func isAssignToOperationTracer(assign *ast.AssignStmt, call *ast.CallExpr) bool {
	if len(assign.Lhs) != 1 || !hasIdent(assign.Lhs, "tracer") {
		return false
	}
	fun, ok := call.Fun.(*ast.Ident)
	return ok && fun.Name == "operationTracer"
}

func isAssignToSpanName(assign *ast.AssignStmt, call *ast.CallExpr) bool {
	if len(assign.Lhs) != 1 || !hasIdent(assign.Lhs, "spanName") {
		return false
	}
	return isSelectorCall(call, "fmt", "Sprintf")
}

func rewriteTracingAssignPreservingContext(stmt ast.Stmt, tracingAlias string) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 || len(assign.Lhs) == 0 {
		return false
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return false
	}
	if !isSpanContextCall(call, tracingAlias) {
		return false
	}

	var kept ast.Expr
	for _, lhsExpr := range assign.Lhs {
		ident, ok := lhsExpr.(*ast.Ident)
		if ok && ident.Name == "span" {
			continue
		}
		if ok && ident.Name == "_" {
			continue
		}
		kept = lhsExpr
		break
	}
	if kept == nil {
		return false
	}

	assign.Lhs = []ast.Expr{kept}
	assign.Rhs = []ast.Expr{call.Args[0]}
	if assign.Tok == token.DEFINE && !hasNonBlankNewDefineLHS(assign) {
		assign.Tok = token.ASSIGN
	}
	return true
}

func isSpanContextCall(call *ast.CallExpr, tracingAlias string) bool {
	if isCallToPackageMethod(call, tracingAlias, "StartSpan") {
		return true
	}
	if isCallToPackageMethod(call, tracingAlias, "PopSpan") {
		return true
	}
	return isSelectorCall(call, "tracer", "StartSpan")
}

func isAssignNopTracerProvider(stmt ast.Stmt, tracingAlias string) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok {
		return false
	}
	if assign.Tok != token.ASSIGN {
		return false
	}
	if len(assign.Rhs) != 1 {
		return false
	}
	return isAddressedTypeName(assign.Rhs[0], tracingAlias, "NopTracerProvider")
}

func rewriteAssignToEmptyStruct(stmt ast.Stmt) {
	assign := stmt.(*ast.AssignStmt)
	assign.Rhs[0] = emptyStructLiteral()
}

func filterDecls(file *ast.File, tracingAlias string) bool {
	filtered := make([]ast.Decl, 0, len(file.Decls))
	changed := false
	for _, decl := range file.Decls {
		if isOperationTracerDecl(decl, tracingAlias) {
			changed = true
			continue
		}
		filtered = append(filtered, decl)
	}
	if changed {
		file.Decls = filtered
	}
	return changed
}

func isOperationTracerDecl(decl ast.Decl, tracingAlias string) bool {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Name == nil || fn.Name.Name != "operationTracer" {
		return false
	}
	if fn.Type == nil {
		return false
	}
	return fieldListHasTracingType(fn.Type.Params, tracingAlias) || fieldListHasTracingType(fn.Type.Results, tracingAlias)
}

func fieldListHasTracingType(fields *ast.FieldList, tracingAlias string) bool {
	if fields == nil {
		return false
	}
	for _, field := range fields.List {
		if isTracingTypeExpr(field.Type, tracingAlias) {
			return true
		}
	}
	return false
}

func replaceTracingTypesInField(field *ast.Field, tracingAlias string) bool {
	if field == nil || field.Type == nil {
		return false
	}
	if !isTracingTypeExpr(field.Type, tracingAlias) {
		return false
	}
	field.Type = ast.NewIdent("any")
	return true
}

func isTracingTypeExpr(expr ast.Expr, tracingAlias string) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		if !ok {
			return false
		}
		if x.Name != tracingAlias {
			return false
		}
		return e.Sel.Name == "TracerProvider" || e.Sel.Name == "Tracer"
	case *ast.StarExpr:
		return isTracingTypeExpr(e.X, tracingAlias)
	default:
		return false
	}
}

func isAddressedTypeName(expr ast.Expr, pkgAlias, typeName string) bool {
	star, ok := expr.(*ast.UnaryExpr)
	if !ok || star.Op != token.AND {
		return false
	}
	lit, ok := star.X.(*ast.CompositeLit)
	if !ok {
		return false
	}
	sel, ok := lit.Type.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return x.Name == pkgAlias && sel.Sel.Name == typeName
}

func emptyStructLiteral() ast.Expr {
	return &ast.CompositeLit{
		Type: &ast.StructType{
			Fields: &ast.FieldList{},
		},
	}
}

func rewriteUnusedStreamLengthBindings(stmts []ast.Stmt) bool {
	changed := false
	for i, stmt := range stmts {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}
		if assign.Tok != token.DEFINE {
			continue
		}
		stmtChanged := false
		for idx, lhsExpr := range assign.Lhs {
			ident, ok := lhsExpr.(*ast.Ident)
			if !ok || ident.Name == "_" {
				continue
			}
			if identUsedInStmts(ident.Name, stmts[i+1:]) {
				continue
			}
			assign.Lhs[idx] = ast.NewIdent("_")
			stmtChanged = true
		}
		if !stmtChanged {
			continue
		}
		if assign.Tok == token.DEFINE && !hasNonBlankNewDefineLHS(assign) {
			assign.Tok = token.ASSIGN
		}
		changed = true
	}
	return changed
}

func identUsedInStmts(name string, stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		used := false
		ast.Inspect(stmt, func(n ast.Node) bool {
			ident, ok := n.(*ast.Ident)
			if ok && ident.Name == name {
				used = true
				return false
			}
			return true
		})
		if used {
			return true
		}
	}
	return false
}

func hasNonBlankNewDefineLHS(assign *ast.AssignStmt) bool {
	if assign.Tok != token.DEFINE {
		return false
	}
	for _, expr := range assign.Lhs {
		ident, ok := expr.(*ast.Ident)
		if !ok || ident.Name == "_" || ident.Obj == nil {
			continue
		}
		if ident.Obj.Decl == assign {
			return true
		}
	}
	return false
}
