// The same work as speed.bx, with github.com/hashicorp/hcl/v2.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

type Address struct {
	Number int    `hcl:"number"`
	Street string `hcl:"street"`
}

type Cafe struct {
	Name    string   `hcl:"name,label"`
	City    string   `hcl:"city"`
	Seats   int      `hcl:"seats"`
	Taxes   float64  `hcl:"taxes"`
	Open    bool     `hcl:"open"`
	Tags    []string `hcl:"tags"`
	Address Address  `hcl:"address,block"`
}

type Region struct {
	Region string `hcl:"region"`
	Cafe   []Cafe `hcl:"cafe,block"`
}

func check(d hcl.Diagnostics) {
	if d.HasErrors() {
		panic(d.Error())
	}
}

// `right` is what the work must give, so that all programs do the same.
func ms(what string, times, right int, work func() int) {
	best := 1e18
	for r := 0; r < 5; r++ {
		start := time.Now()
		for i := 0; i < times; i++ {
			if got := work(); got != right {
				panic(fmt.Sprintf("%s: got %d, and %d is right", what, got, right))
			}
		}
		if took := float64(time.Since(start).Nanoseconds()) / 1e6 / float64(times); took < best {
			best = took
		}
	}
	fmt.Printf("%s~Go~%f\n", what, best)
}

func workedOut(body *hclsyntax.Body, ctx *hcl.EvalContext) int {
	count := 0
	for _, a := range body.Attributes {
		_, d := a.Expr.Value(ctx)
		check(d)
		count++
	}
	for _, b := range body.Blocks {
		count += workedOut(b.Body, ctx)
	}
	return count
}

func read(text []byte) *hclsyntax.Body {
	f, d := hclsyntax.ParseConfig(text, "", hcl.InitialPos)
	check(d)
	return f.Body.(*hclsyntax.Body)
}

func main() {
	dir := os.Args[1]
	text, _ := os.ReadFile(dir + "/main.hcl")
	plain, _ := os.ReadFile(dir + "/cafes.hcl")
	asJSON, _ := os.ReadFile(dir + "/cafes.json")

	drink := func(name string, price int64) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal(name), "price": cty.NumberIntVal(price)})
	}
	ctx := &hcl.EvalContext{
		Variables: map[string]cty.Value{"var": cty.ObjectVal(map[string]cty.Value{
			"region": cty.StringVal("ca-east"),
			"seats":  cty.TupleVal([]cty.Value{cty.NumberIntVal(4), cty.NumberIntVal(8), cty.NumberIntVal(15)}),
			"open":   cty.True,
			"drinks": cty.TupleVal([]cty.Value{drink("latte", 5), drink("tea", 3), drink("mocha", 6)}),
		})},
		Functions: map[string]function.Function{"upper": stdlib.UpperFunc, "lower": stdlib.LowerFunc, "join": stdlib.JoinFunc},
	}

	ms("Read a file of 660 KB", 2, 1000, func() int { return len(read(text).Blocks) })
	body := read(text)
	ms("Work out its 11,001 values", 2, 11001, func() int { return workedOut(body, ctx) })

	numbers := make([]cty.Value, 10000)
	for i := range numbers {
		numbers[i] = cty.NumberIntVal(int64(i))
	}
	list := &hcl.EvalContext{Variables: map[string]cty.Value{"numbers": cty.TupleVal(numbers)}}
	e, d := hclsyntax.ParseExpression([]byte(`[for n in numbers : "n${n * 2 + 1}" if n % 3 == 0]`), "", hcl.InitialPos)
	check(d)
	ms("A `for` over 10,000 numbers", 5, 3334, func() int {
		v, d := e.Value(list)
		check(d)
		return v.LengthInt()
	})

	fill := func(body hcl.Body) int {
		var r Region
		check(gohcl.DecodeBody(body, nil, &r))
		return len(r.Cafe)
	}
	ms("Fill a type with 1,000 blocks", 2, 1000, func() int { return fill(read(plain)) })
	ms("Fill it from JSON", 2, 1000, func() int {
		f, d := hcljson.Parse(asJSON, "")
		check(d)
		return fill(f.Body)
	})

	change := func() int {
		f, d := hclwrite.ParseConfig(plain, "", hcl.InitialPos)
		check(d)
		f.Body().FirstMatchingBlock("cafe", []string{"c500"}).Body().SetAttributeValue("seats", cty.NumberIntVal(99))
		return len(f.Bytes())
	}
	ms("Open, change one value, write", 2, change(), change)

	size := len(hclwrite.Format(text))
	ms("Lay it out as `terraform fmt`", 2, size, func() int { return len(hclwrite.Format(text)) })

	var r Region
	check(gohcl.DecodeBody(read(plain), nil, &r))
	write := func() int {
		f := hclwrite.NewEmptyFile()
		gohcl.EncodeIntoBody(&r, f.Body())
		return len(f.Bytes())
	}
	ms("Write 1,000 blocks from a type", 2, write(), write)
}
