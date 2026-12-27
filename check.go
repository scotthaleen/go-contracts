package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const appPath = "github.com/scotthaleen/go-app"

var analyzer = newAnalyzer()

func newAnalyzer() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name: "contracts",
		Doc:  "check go-app startup context use and HTTP handler dependencies",
	}
	extra := a.Flags.String("lifecycle", "", "additional lifecycle import path (internal/... is relative to the current module)")
	startup := a.Flags.Bool("app001", true, "check startup context use in goroutines")
	handlers := a.Flags.Bool("app002", true, "check HTTP handler registry lookups")
	a.Run = func(pass *analysis.Pass) (any, error) {
		p := *extra
		if p != "" {
			if path.Clean(p) != p || strings.HasPrefix(p, "/") || strings.HasPrefix(p, ".") || strings.ContainsAny(p, " ,\\\t\n") {
				return nil, fmt.Errorf("invalid lifecycle import path %q", p)
			}
			if strings.HasPrefix(p, "internal/") {
				if pass.Module == nil || pass.Module.Path == "" {
					return nil, fmt.Errorf("cannot resolve %q without module metadata; specify the full lifecycle import path", p)
				}
				p = pass.Module.Path + "/" + p
			}
		}
		return run(pass, p, *startup, *handlers)
	}
	return a
}

// Check function identities, not import aliases or method names. A Start
// method is only a startup boundary when registered with app.WithOnStart.
func appCall(info *types.Info, call *ast.CallExpr, extra string) string {
	f := typeutil.StaticCallee(info, call)
	if f == nil || f.Pkg() == nil || f.Signature().Recv() != nil {
		return ""
	}
	if pkg := f.Pkg().Path(); pkg != appPath && pkg != extra {
		return ""
	}
	return f.Name()
}

func run(pass *analysis.Pass, extra string, startup, handlers bool) (any, error) {
	info := pass.TypesInfo
	decls := make(map[*types.Func]*ast.FuncDecl)
	starts := make(map[*ast.BlockStmt]*types.Signature)
	var callbacks []ast.Expr
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Body != nil {
					fn := info.Defs[x.Name].(*types.Func)
					decls[fn.Origin()] = x
					if handlers {
						checkHandler(pass, fn.Signature(), x.Body, extra)
					}
				}
			case *ast.FuncLit:
				if handlers {
					checkHandler(pass, info.TypeOf(x).(*types.Signature), x.Body, extra)
				}
			case *ast.CallExpr:
				if startup && appCall(info, x, extra) == "WithOnStart" && len(x.Args) == 1 {
					callbacks = append(callbacks, ast.Unparen(x.Args[0]))
				}
			}
			return true
		})
	}
	for _, cb := range callbacks {
		var obj types.Object
		switch x := cb.(type) {
		case *ast.FuncLit:
			starts[x.Body] = info.TypeOf(x).(*types.Signature)
		case *ast.Ident:
			obj = info.ObjectOf(x)
		case *ast.SelectorExpr:
			obj = info.ObjectOf(x.Sel)
		}
		if fn, ok := obj.(*types.Func); ok {
			if d := decls[fn.Origin()]; d != nil {
				starts[d.Body] = info.Defs[d.Name].(*types.Func).Signature()
			}
		}
	}
	for body, sig := range starts {
		if sig.Params().Len() == 1 {
			checkStartup(pass, body, sig.Params().At(0))
		}
	}
	return nil, nil
}

func named(t types.Type, path, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == path && n.Obj().Name() == name
}

func handler(sig *types.Signature) bool {
	p := sig.Params()
	if p.Len() == 1 && sig.Results().Len() == 1 {
		return named(p.At(0).Type(), "github.com/labstack/echo/v4", "Context") && types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type())
	}
	if p.Len() != 2 || sig.Results().Len() != 0 {
		return false
	}
	ptr, ok := types.Unalias(p.At(1).Type()).(*types.Pointer)
	return ok && named(p.At(0).Type(), "net/http", "ResponseWriter") && named(ptr.Elem(), "net/http", "Request")
}

func checkHandler(pass *analysis.Pass, sig *types.Signature, body *ast.BlockStmt, extra string) {
	if !handler(sig) {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			// Nested HTTP handlers get their own check.
			return !handler(pass.TypesInfo.TypeOf(x).(*types.Signature))
		case *ast.CallExpr:
			switch appCall(pass.TypesInfo, x, extra) {
			case "Get", "MustGet":
				pass.Reportf(x.Pos(), "APP002: registry lookup in HTTP handler; resolve dependencies at startup and pass them to the handler")
			}
		}
		return true
	})
}

// Only follow context constructors that propagate parent cancellation.
// For multi-result calls the first value is the child context.
func source(info *types.Info, expr ast.Expr) *ast.Ident {
	for expr != nil {
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			return x
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(info, x)
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "context" || len(x.Args) == 0 {
				return nil
			}
			switch fn.Name() {
			case "WithCancel", "WithCancelCause", "WithDeadline", "WithDeadlineCause",
				"WithTimeout", "WithTimeoutCause", "WithValue":
				expr = x.Args[0]
			default:
				return nil
			}
		default:
			return nil
		}
	}
	return nil
}

// Track simple local aliases by object identity. Drop reassigned variables
// rather than speculate about which value reaches a goroutine.
func checkStartup(pass *analysis.Pass, body *ast.BlockStmt, param *types.Var) {
	info := pass.TypesInfo
	parent := make(map[types.Object]types.Object)
	changed := map[types.Object]bool{}
	var launches []*ast.GoStmt
	bind := func(lhs, rhs ast.Expr) {
		id, ok := ast.Unparen(lhs).(*ast.Ident)
		if !ok || id.Name == "_" {
			return
		}
		if info.Defs[id] == nil {
			changed[info.Uses[id]] = true
			return
		}
		if src := source(info, rhs); src != nil {
			parent[info.Defs[id]] = info.Uses[src]
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			launches = append(launches, x)
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE || x.Tok == token.ASSIGN {
				for i, left := range x.Lhs {
					if i < len(x.Rhs) {
						bind(left, x.Rhs[i])
					} else {
						bind(left, nil)
					}
				}
			}
		case *ast.ValueSpec:
			for i, v := range x.Values {
				bind(x.Names[i], v)
			}
		}
		return true
	})
	isStartup := func(id *ast.Ident) bool {
		for obj := info.Uses[id]; obj != nil && !changed[obj]; obj = parent[obj] {
			if obj == param {
				return true
			}
		}
		return false
	}
	for _, launch := range launches {
		var hit *ast.Ident
		// Arguments like app.MustGet[app.RuntimeContext](ctx) are
		// evaluated synchronously before the goroutine is created.
		for _, arg := range launch.Call.Args {
			if id := source(info, arg); id != nil && isStartup(id) {
				hit = id
				break
			}
		}
		if f, ok := ast.Unparen(launch.Call.Fun).(*ast.FuncLit); ok && hit == nil {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && isStartup(id) {
					hit = id
				}
				return hit == nil
			})
		}
		if hit != nil {
			pass.Reportf(hit.Pos(), "APP001: goroutine uses startup context %s; join it before startup returns or use app.RuntimeContext for runtime work", hit.Name)
		}
	}
}
