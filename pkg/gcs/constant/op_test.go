package constant

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

func TestBinaryOpNumberAndString(t *testing.T) {
	ops := []ast.Token{
		{Typ: ast.ItemPlus, Val: "+"},
		{Typ: ast.ItemMinus, Val: "-"},
		{Typ: ast.OpEqual, Val: "=="},
		{Typ: ast.OpLessThan, Val: "<"},
	}
	for _, op := range ops {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("1 %v \"a\": expecting an error, got panic: %v", op.Val, r)
				}
			}()
			res, err := BinaryOp(op, &number{ival: 1}, &strval{str: "a"})
			if err == nil {
				t.Errorf("1 %v \"a\": expecting an error, got %v", op.Val, res)
			}
		}()
	}
}

func TestBinaryOpNumbers(t *testing.T) {
	res, err := BinaryOp(ast.Token{Typ: ast.ItemPlus, Val: "+"}, &number{ival: 1}, &number{ival: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Inspect(); got != "3" {
		t.Errorf("expecting 1 + 2 to be 3, got %v", got)
	}
}
