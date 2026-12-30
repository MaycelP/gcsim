package eval

import (
	"log"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/parser"
)

// runReturnProg runs a program that ends with "return <expr>;" and returns the
// returned number.
func runReturnProg(t *testing.T, prog string) int64 {
	t.Helper()
	file := ast.NewFile()
	p := parser.New(file, prog)
	_, gcsl, err := p.Parse()
	if err != nil {
		t.Fatal(err)
	}
	eval, _ := NewEvaluator(file, gcsl, nil)
	eval.Log = log.Default()
	resultChan := make(chan Obj)
	go func() {
		res, _ := eval.Run()
		resultChan <- res
	}()
	for {
		eval.Continue()
		a, err := eval.NextAction()
		if a == nil {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	result := <-resultChan
	if eval.Err() != nil {
		t.Fatal(eval.Err())
	}
	res, ok := result.(*retval)
	if !ok {
		t.Fatalf("expecting program to return a retval, got %T", result)
	}
	val, ok := res.res.(*number)
	if !ok {
		t.Fatalf("expecting number for return, got %v", res.res.Typ())
	}
	return val.ival
}

func TestReturnInsideForLoop(t *testing.T) {
	prog := `
	fn firstover(n number) number {
		for let i = 0; i < 10; i = i + 1 {
			if i > n {
				return i;
			}
		}
		return 99;
	}
	return firstover(3);
	`
	if got := runReturnProg(t, prog); got != 4 {
		t.Errorf("expecting return inside for loop to give 4, got %v", got)
	}
}

func TestReturnInsideWhileLoop(t *testing.T) {
	prog := `
	let wcount = 0;
	fn f() number {
		while wcount < 20 {
			wcount = wcount + 1;
			return 7;
		}
		return 99;
	}
	let r = f();
	return r * 100 + wcount;
	`
	// return on the first pass: r = 7 and the loop body ran once
	if got := runReturnProg(t, prog); got != 701 {
		t.Errorf("expecting return inside while loop to give 701, got %v", got)
	}
}

func TestReturnInsideNestedLoops(t *testing.T) {
	prog := `
	fn find() number {
		for let i = 0; i < 5; i = i + 1 {
			let j = 0;
			while j < 5 {
				j = j + 1;
				if i * j == 6 {
					return i * 10 + j;
				}
			}
		}
		return 99;
	}
	return find();
	`
	if got := runReturnProg(t, prog); got != 23 {
		t.Errorf("expecting return inside nested loops to give 23, got %v", got)
	}
}

func TestBreakContinueInsideLoops(t *testing.T) {
	prog := `
	let sum = 0;
	for let i = 0; i < 10; i = i + 1 {
		if i == 2 {
			continue;
		}
		if i == 5 {
			break;
		}
		sum = sum + i;
	}
	return sum;
	`
	// 0 + 1 + 3 + 4
	if got := runReturnProg(t, prog); got != 8 {
		t.Errorf("expecting break/continue to give 8, got %v", got)
	}
}

func TestContinueInsideSwitchInsideLoop(t *testing.T) {
	prog := `
	let hits = 0;
	for let j = 0; j < 4; j = j + 1 {
		switch j {
		case 1:
			continue;
		default:
			hits = hits + 1;
		}
		hits = hits + 10;
	}
	return hits;
	`
	// j = 0, 2, 3 each add 1 + 10; j = 1 skips the rest of the loop body
	if got := runReturnProg(t, prog); got != 33 {
		t.Errorf("expecting continue inside a switch case to skip the rest of the loop body and give 33, got %v", got)
	}
}

func TestContinueInsideSwitchInsideWhileLoop(t *testing.T) {
	prog := `
	let hits = 0;
	let j = 0;
	while j < 4 {
		j = j + 1;
		switch j {
		case 2:
			continue;
		case 3:
			hits = hits + 100;
		}
		hits = hits + 10;
	}
	return hits;
	`
	// j = 1, 3, 4 each add 10; j = 3 also adds 100; j = 2 skips the rest
	if got := runReturnProg(t, prog); got != 130 {
		t.Errorf("expecting continue inside a switch case to skip the rest of the while body and give 130, got %v", got)
	}
}
