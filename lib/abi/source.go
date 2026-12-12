package abi

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var moduleLine = regexp.MustCompile(`(?m)^\s*module\s*=\s*"([^"]+)"`)

// FromSource builds a Realm by parsing the .gno files in dir.
// Gno syntax is a subset of Go, so the standard Go parser reads it.
// Test files (_test.gno, _filetest.gno) are skipped.
//
// Input: the realm directory; pkgPath may be empty to read it from gnomod.toml.
// Output: the Realm with doc comments, functions sorted by name.
// Errors: the directory has no .gno files, a file does not parse, or no
// package path is known.
func FromSource(dir, pkgPath string) (Realm, error) {
	if pkgPath == "" {
		if b, err := os.ReadFile(filepath.Join(dir, "gnomod.toml")); err == nil {
			if m := moduleLine.FindSubmatch(b); m != nil {
				pkgPath = string(m[1])
			}
		}
	}
	if pkgPath == "" {
		return Realm{}, fmt.Errorf("abi: no package path given and none in %s/gnomod.toml", dir)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.gno"))
	if err != nil {
		return Realm{}, err
	}
	fset := token.NewFileSet()
	r := Realm{PkgPath: pkgPath, Source: "source"}
	n := 0
	for _, path := range files {
		base := filepath.Base(path)
		if strings.HasSuffix(base, "_test.gno") || strings.HasSuffix(base, "_filetest.gno") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return Realm{}, fmt.Errorf("abi: parse %s: %w", base, err)
		}
		n++
		if f.Doc != nil && r.Doc == "" {
			r.Doc = strings.TrimSpace(f.Doc.Text())
		}
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || !isExported(fd.Name.Name) || fd.Name.Name == "init" {
				continue
			}
			r.Funcs = append(r.Funcs, funcFromDecl(fset, fd))
		}
	}
	if n == 0 {
		return Realm{}, fmt.Errorf("abi: no .gno files in %s", dir)
	}
	r.sort()
	return r, nil
}

func funcFromDecl(fset *token.FileSet, fd *ast.FuncDecl) Func {
	f := Func{Name: fd.Name.Name}
	if fd.Doc != nil {
		f.Doc = strings.TrimSpace(fd.Doc.Text())
	}
	params := fieldList(fset, fd.Type.Params)
	if len(params) > 0 && IsRealmType(params[0].Type) {
		f.Crossing = true
		params = params[1:]
	}
	f.Params = params
	f.Results = fieldList(fset, fd.Type.Results)
	return f
}

// fieldList flattens `a, b address` into two params and names unnamed ones
// arg0, arg1, ... so generated code always has a usable name.
func fieldList(fset *token.FileSet, fl *ast.FieldList) []Param {
	if fl == nil {
		return nil
	}
	var out []Param
	for _, field := range fl.List {
		typ := exprString(fset, field.Type)
		if len(field.Names) == 0 {
			out = append(out, Param{Name: fmt.Sprintf("arg%d", len(out)), Type: typ})
			continue
		}
		for _, name := range field.Names {
			nm := name.Name
			if nm == "_" {
				nm = fmt.Sprintf("arg%d", len(out))
			}
			out = append(out, Param{Name: nm, Type: typ})
		}
	}
	return out
}

func exprString(fset *token.FileSet, e ast.Expr) string {
	var sb strings.Builder
	_ = printer.Fprint(&sb, fset, e)
	return sb.String()
}

func isExported(name string) bool {
	for _, r := range name {
		return unicode.IsUpper(r)
	}
	return false
}
