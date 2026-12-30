package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// helperTrees has the encoded modules of helper sources. Many packages get
// the same helper, each its own copy of the tree.
var helperTrees = map[string][]byte{}

// helperStatements are the declarations of a helper written in Able.
func helperStatements(source string) ([]ast.Statement, error) {
	tree := helperTrees[source]
	if tree == nil {
		p, err := parser.NewModuleParser()
		if err != nil {
			return nil, err
		}
		defer p.Close()
		module, err := p.ParseModule([]byte(source))
		if err != nil {
			return nil, err
		}
		tree = ast.Encode(module)
		helperTrees[source] = tree
	}
	root, err := ast.Decode(tree)
	if err != nil {
		return nil, err
	}
	module, ok := root.(*ast.Module)
	if !ok {
		return nil, fmt.Errorf("a helper is no module")
	}
	return module.Body, nil
}
