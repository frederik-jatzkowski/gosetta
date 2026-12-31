package specload

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/generator"
)

// result is the value of a function that a spec calls.
type result struct {
	value reflect.Value
	err   error
}

// placed is implemented by every spec.
type placed interface{ SetLocation(generator.Location) }

func isSpec(value reflect.Value) bool {
	_, ok := value.Interface().(placed)
	return ok
}

// roots maps the functions of the eDSL package to their counterparts.
var roots = map[string]reflect.Value{
	"Pipelines":        reflect.ValueOf(generator.Pipelines),
	"Syntax":           reflect.ValueOf(generator.Syntax),
	"Graphs":           reflect.ValueOf(generator.Graphs),
	"Attributes":       reflect.ValueOf(generator.Attributes),
	"Passes":           reflect.ValueOf(generator.Passes),
	"IR":               reflect.ValueOf(generator.IR),
	"NewCompilerTypes": reflect.ValueOf(generator.NewCompilerTypes),
}

// evaluator reads the body of one function.
type evaluator struct {
	*loader
	pkg       *pkg
	info      *types.Info
	variables map[types.Object]reflect.Value
}

// call evaluates a function without parameters once.
func (l *loader) call(p *pkg, fn *ast.FuncDecl) (reflect.Value, error) {
	if known, ok := p.results[fn.Name.Name]; ok {
		return known.value, known.err
	}
	p.results[fn.Name.Name] = result{err: l.fail(fn.Pos(), fmt.Errorf("%s calls itself", fn.Name.Name))}
	value, err := l.evaluate(p, fn)
	p.results[fn.Name.Name] = result{value, err}
	return value, err
}

func (l *loader) evaluate(p *pkg, fn *ast.FuncDecl) (reflect.Value, error) {
	if err := l.check(p); err != nil {
		return reflect.Value{}, err
	}
	// Generating a dependency can replace the checked version of this package.
	e := evaluator{loader: l, pkg: p, info: p.info, variables: map[types.Object]reflect.Value{}}
	if fn.Body == nil {
		return reflect.Value{}, l.fail(fn.Pos(), fmt.Errorf("function %s has no body", fn.Name.Name))
	}
	for _, issue := range p.errs {
		if !issue.Soft && fn.Pos() <= issue.Pos && issue.Pos < fn.End() {
			return reflect.Value{}, l.fail(issue.Pos, l.explain(p, issue))
		}
	}
	for _, stmt := range fn.Body.List {
		switch stmt := stmt.(type) {
		case *ast.AssignStmt:
			if err := e.assign(stmt); err != nil {
				return reflect.Value{}, err
			}
			continue
		case *ast.ReturnStmt:
			if len(stmt.Results) == 1 {
				return e.expression(stmt.Results[0])
			}
		}
		return reflect.Value{}, e.unsupported(stmt)
	}
	return reflect.Value{}, l.fail(fn.End(), fmt.Errorf("%s returns nothing", fn.Name.Name))
}

// explain adds the reason if a spec refers to a declaration that does not check.
func (l *loader) explain(p *pkg, issue types.Error) error {
	message := issue.Msg
	if strings.Contains(message, "invalid type") || strings.HasPrefix(message, "undefined:") || strings.HasPrefix(message, "could not import") {
		for _, imported := range p.types.Imports() {
			if other := l.packages[imported.Path()]; other != nil {
				for _, cause := range other.errs {
					if !cause.Soft {
						message += fmt.Sprintf("\n\t%s: %s", l.position(cause.Pos), cause.Msg)
						break
					}
				}
			}
		}
	}
	return errors.New(message)
}

func (e *evaluator) assign(stmt *ast.AssignStmt) error {
	if stmt.Tok != token.DEFINE || len(stmt.Lhs) != len(stmt.Rhs) {
		return e.unsupported(stmt)
	}
	values := make([]reflect.Value, len(stmt.Rhs))
	for i, expr := range stmt.Rhs {
		value, err := e.expression(expr)
		if err != nil {
			return err
		}
		values[i] = value
	}
	for i, target := range stmt.Lhs {
		name, ok := target.(*ast.Ident)
		if !ok || name.Name != "_" && e.info.Defs[name] == nil {
			return e.unsupported(stmt)
		}
		e.variables[e.info.Defs[name]] = values[i]
	}
	return nil
}

func (e *evaluator) unsupported(node ast.Node) error {
	return e.fail(node.Pos(), fmt.Errorf("specs are read, not run: %s is not supported", describe(node)))
}

func describe(node ast.Node) string {
	switch node := node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return `"for"`
	case *ast.IfStmt:
		return `"if"`
	case *ast.SwitchStmt, *ast.TypeSwitchStmt:
		return `"switch"`
	case *ast.DeferStmt:
		return `"defer"`
	case *ast.GoStmt:
		return `"go"`
	case *ast.DeclStmt:
		return "a declaration"
	case *ast.AssignStmt:
		return fmt.Sprintf("this assignment with %q", node.Tok)
	case *ast.ReturnStmt:
		return "a return of several values"
	case *ast.ExprStmt:
		return "a statement without a result"
	case *ast.FuncLit:
		return "a function literal"
	case *ast.CompositeLit:
		return "a composite literal"
	case *ast.UnaryExpr:
		return fmt.Sprintf("the operator %q", node.Op)
	case *ast.BinaryExpr:
		return fmt.Sprintf("the operator %q", node.Op)
	case *ast.CallExpr:
		return "this call"
	case ast.Stmt:
		return "this statement"
	default:
		return "this expression"
	}
}

// expression returns a value of the generator package. References to functions
// are *generator.Func and constants are generator.Constant.
func (e *evaluator) expression(expr ast.Expr) (reflect.Value, error) {
	expr = ast.Unparen(expr)
	known := e.info.Types[expr]
	if known.Value != nil {
		return reflect.ValueOf(generator.Constant{Value: known.Value, Type: e.types.Of(types.Default(known.Type))}), nil
	}
	if known.IsNil() {
		return reflect.Value{}, nil
	}
	switch expr := expr.(type) {
	case *ast.CallExpr:
		return e.callExpression(expr)
	case *ast.Ident:
		if value, ok := e.variables[e.info.Uses[expr]]; ok {
			return value, nil
		}
	}
	if fn, receiver := e.function(expr); fn != nil && !known.IsType() {
		if err := e.valid(expr, fn, known.Type); err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(e.reference(fn, receiver, known.Type)), nil
	}
	return reflect.Value{}, e.unsupported(expr)
}

// function resolves a reference to a package function or a method expression.
func (e *evaluator) function(expr ast.Expr) (fn *types.Func, receiver types.Type) {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		fn, _ = e.info.Uses[expr].(*types.Func)
	case *ast.IndexExpr:
		return e.function(expr.X)
	case *ast.IndexListExpr:
		return e.function(expr.X)
	case *ast.SelectorExpr:
		if selection := e.info.Selections[expr]; selection != nil {
			if selection.Kind() == types.MethodExpr {
				fn, _ = selection.Obj().(*types.Func)
				receiver = selection.Recv()
			}
			return fn, receiver
		}
		fn, _ = e.info.Uses[expr.Sel].(*types.Func)
	}
	return fn, nil
}

// valid reports the cause if the signature of a helper refers to a type that
// does not exist.
func (e *evaluator) valid(expr ast.Expr, fn *types.Func, signature types.Type) error {
	if !strings.Contains(types.TypeString(signature, nil), "invalid type") {
		return nil
	}
	if decl := e.declaration(fn); decl != nil {
		for _, issue := range e.packages[fn.Pkg().Path()].errs {
			if !issue.Soft && decl.Pos() <= issue.Pos && issue.Pos < decl.End() {
				return e.fail(issue.Pos, errors.New(issue.Msg))
			}
		}
	}
	return e.fail(expr.Pos(), fmt.Errorf("the signature of %s has an invalid type", fn.Name()))
}

func (e *evaluator) reference(fn *types.Func, receiver, signature types.Type) *generator.Func {
	ref := &generator.Func{Name: fn.Name(), Type: e.types.Of(signature)}
	if fn.Pkg() != nil {
		ref.Package, ref.PackageName = fn.Pkg().Path(), fn.Pkg().Name()
	}
	if receiver != nil {
		ref.Receiver = e.types.Of(receiver)
	}
	if decl := e.declaration(fn); decl != nil && decl.Doc != nil {
		for _, comment := range decl.Doc.List {
			ref.Exported = ref.Exported || comment.Text == "//golean:export"
		}
	}
	return ref
}

// declaration finds the source of a function in the module.
func (l *loader) declaration(fn *types.Func) *ast.FuncDecl {
	if fn.Pkg() == nil || l.packages[fn.Pkg().Path()] == nil {
		return nil
	}
	for _, syntax := range l.packages[fn.Pkg().Path()].files() {
		for _, decl := range syntax.Decls {
			if decl, ok := decl.(*ast.FuncDecl); ok && decl.Name.Pos() == fn.Pos() {
				return decl
			}
		}
	}
	return nil
}

func (e *evaluator) callExpression(call *ast.CallExpr) (reflect.Value, error) {
	callee := ast.Unparen(call.Fun)
	switch index := callee.(type) {
	case *ast.IndexExpr:
		callee = index.X
	case *ast.IndexListExpr:
		callee = index.X
	}
	var name *ast.Ident
	var receiver ast.Expr
	switch callee := ast.Unparen(callee).(type) {
	case *ast.Ident:
		name = callee
	case *ast.SelectorExpr:
		name = callee.Sel
		if selection := e.info.Selections[callee]; selection != nil {
			if selection.Kind() != types.MethodVal {
				return reflect.Value{}, e.unsupported(call)
			}
			receiver = callee.X
		}
	default:
		return reflect.Value{}, e.unsupported(call)
	}
	fn, _ := e.info.Uses[name].(*types.Func)
	if fn == nil || fn.Pkg() == nil || call.Ellipsis.IsValid() {
		return reflect.Value{}, e.unsupported(call)
	}
	if fn.Pkg().Path() != dslPath {
		return e.callSpecFunction(call, fn, receiver)
	}

	var target reflect.Value
	if receiver != nil {
		value, err := e.expression(receiver)
		if err != nil {
			return reflect.Value{}, err
		}
		if value.IsValid() {
			target = value.MethodByName(fn.Name())
		}
	} else {
		target = roots[fn.Name()]
	}
	if !target.IsValid() {
		return reflect.Value{}, e.fail(call.Pos(), fmt.Errorf("gosetta.%s is not implemented", fn.Name()))
	}
	var args []reflect.Value
	for arg := range e.info.Instances[name].TypeArgs.Types() {
		args = append(args, reflect.ValueOf(e.types.Of(arg)))
	}
	signature := target.Type()
	for _, expr := range call.Args {
		value, err := e.expression(expr)
		if err != nil {
			return reflect.Value{}, err
		}
		param := reflect.TypeFor[any]()
		switch last := signature.NumIn() - 1; {
		case signature.IsVariadic() && len(args) >= last:
			param = signature.In(last).Elem()
		case len(args) <= last:
			param = signature.In(len(args))
		default:
			return reflect.Value{}, e.fail(call.Pos(), fmt.Errorf("gosetta.%s does not match its implementation", fn.Name()))
		}
		arg, err := argument(value, param)
		if err != nil {
			return reflect.Value{}, e.fail(expr.Pos(), err)
		}
		args = append(args, arg)
	}
	value := target.Call(args)[0]
	if spec, ok := value.Interface().(placed); ok {
		spec.SetLocation(e.location(e.pkg))
	}
	return value, nil
}

// argument converts a value to a parameter type of the generator.
func argument(value reflect.Value, param reflect.Type) (reflect.Value, error) {
	if !value.IsValid() {
		return reflect.Zero(param), nil
	}
	if value.Type().AssignableTo(param) {
		return value, nil
	}
	if constantValue, ok := value.Interface().(generator.Constant); ok && param.Kind() == reflect.String {
		return reflect.ValueOf(constant.StringVal(constantValue.Value)).Convert(param), nil
	}
	return reflect.Value{}, fmt.Errorf("expected a named helper function")
}

// callSpecFunction evaluates a function that builds a spec or a part of one.
func (e *evaluator) callSpecFunction(call *ast.CallExpr, fn *types.Func, receiver ast.Expr) (reflect.Value, error) {
	if receiver != nil || len(call.Args) != 0 || !e.local(fn.Pkg().Path()) {
		return reflect.Value{}, e.unsupported(call)
	}
	decl := e.declaration(fn)
	if decl == nil {
		return reflect.Value{}, e.unsupported(call)
	}
	return e.call(e.packages[fn.Pkg().Path()], decl)
}

func (l *loader) location(p *pkg) generator.Location {
	return generator.Location{
		StageLocation: generator.StageLocation{Package: p.name, OutputDir: p.dir, ImportPath: p.path},
		Root:          l.root, Module: l.module,
	}
}

// methodConstant evaluates a method like Kind of a token type.
func (l *loader) methodConstant(receiver *generator.Type, method string) (constant.Value, error) {
	p := l.packages[receiver.PkgPath()]
	if p == nil {
		return nil, fmt.Errorf("%s must be declared in the module", receiver)
	}
	if err := l.check(p); err != nil {
		return nil, err
	}
	for _, syntax := range p.files() {
		for _, decl := range syntax.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != method || fn.Recv == nil || fn.Body == nil || len(fn.Body.List) != 1 {
				continue
			}
			if name, ok := fn.Recv.List[0].Type.(*ast.Ident); !ok || name.Name != receiver.Name() {
				continue
			}
			if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
				if err := types.CheckExpr(l.fset, p.types, token.NoPos, ret.Results[0], info); err == nil && info.Types[ret.Results[0]].Value != nil {
					return info.Types[ret.Results[0]].Value, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("method %s must return a constant", method)
}
