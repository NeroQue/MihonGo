package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
)

type Block struct {
	ID    int    `json:"id"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Kind  string `json:"kind"`
	First string `json:"first"`
	Lines int    `json:"lines"`
}

func main() {
	var ms []Block
	b, err := os.ReadFile("manifest.json")
	if err != nil { panic(err) }
	if err := json.Unmarshal(b, &ms); err != nil { panic(err) }
	pkg := regexp.MustCompile(`(?m)^package \w+\n?`)
	for _, m := range ms {
		if m.Kind != "file" { continue }
		raw, err := os.ReadFile(fmt.Sprintf("blocks/b%03d/snippet.go.txt", m.ID))
		if err != nil { panic(err) }
		src := "package p\n" + pkg.ReplaceAllString(string(raw), "") + "\n"
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
		if err != nil {
			fmt.Printf("%3d PARSE-ERR %v\n", m.ID, err)
			continue
		}
		var bodyless, funcs, types []string
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				funcs = append(funcs, x.Name.Name)
				if x.Body == nil { bodyless = append(bodyless, x.Name.Name) }
			case *ast.GenDecl:
				for _, s := range x.Specs {
					if ts, ok := s.(*ast.TypeSpec); ok { types = append(types, ts.Name.Name) }
				}
			}
		}
		if len(bodyless) > 0 {
			fmt.Printf("%3d OUTLINE %-34s funcs=%v types=%v\n", m.ID, m.File, bodyless, types)
		} else {
			fmt.Printf("%3d COMPLETE %-33s funcs=%v types=%v\n", m.ID, m.File, funcs, types)
		}
	}
}
