// The Go side of the comparison: what HashiCorp's library says of each case, in the same
// words as compare.bx. See run.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/tryfunc"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

func scope() *hcl.EvalContext {
	cafe := func(name, seats string) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal(name), "seats": cty.StringVal(seats)})
	}
	letters := []cty.Value{cty.StringVal("a"), cty.StringVal("b")}
	return &hcl.EvalContext{
		Variables: map[string]cty.Value{
			"city":         cty.StringVal("Montreal"),
			"seats":        cty.NumberIntVal(24),
			"price":        cty.MustParseNumberVal("3.75"),
			"open":         cty.True,
			"nothing":      cty.NullVal(cty.DynamicPseudoType),
			"cafes":        cty.TupleVal([]cty.Value{cafe("Plateau", "24"), cafe("Laval", "8")}),
			"list":         cty.ListVal(letters),
			"set":          cty.SetVal(letters),
			"map":          cty.MapVal(map[string]cty.Value{"a": cty.StringVal("x"), "b": cty.StringVal("y")}),
			"later":        cty.UnknownVal(cty.String),
			"later_number": cty.UnknownVal(cty.Number),
			"later_list":   cty.UnknownVal(cty.List(cty.String)),
			"anything":     cty.DynamicVal,
		},
		Functions: map[string]function.Function{
			"abs": stdlib.AbsoluteFunc, "ceil": stdlib.CeilFunc, "floor": stdlib.FloorFunc, "int": stdlib.IntFunc,
			"log": stdlib.LogFunc, "max": stdlib.MaxFunc, "min": stdlib.MinFunc, "parseint": stdlib.ParseIntFunc,
			"pow": stdlib.PowFunc, "signum": stdlib.SignumFunc,
			"chomp": stdlib.ChompFunc, "format": stdlib.FormatFunc, "formatlist": stdlib.FormatListFunc,
			"indent": stdlib.IndentFunc, "join": stdlib.JoinFunc, "lower": stdlib.LowerFunc, "regex": stdlib.RegexFunc,
			"regexall": stdlib.RegexAllFunc, "regexreplace": stdlib.RegexReplaceFunc, "replace": stdlib.ReplaceFunc,
			"split": stdlib.SplitFunc, "strlen": stdlib.StrlenFunc, "strrev": stdlib.ReverseFunc, "substr": stdlib.SubstrFunc,
			"title": stdlib.TitleFunc, "trim": stdlib.TrimFunc, "trimprefix": stdlib.TrimPrefixFunc,
			"trimspace": stdlib.TrimSpaceFunc, "trimsuffix": stdlib.TrimSuffixFunc, "upper": stdlib.UpperFunc,
			"chunklist": stdlib.ChunklistFunc, "coalesce": stdlib.CoalesceFunc, "coalescelist": stdlib.CoalesceListFunc,
			"compact": stdlib.CompactFunc, "concat": stdlib.ConcatFunc, "contains": stdlib.ContainsFunc,
			"distinct": stdlib.DistinctFunc, "element": stdlib.ElementFunc, "flatten": stdlib.FlattenFunc,
			"hasindex": stdlib.HasIndexFunc, "keys": stdlib.KeysFunc, "length": stdlib.LengthFunc,
			"lookup": stdlib.LookupFunc, "merge": stdlib.MergeFunc, "range": stdlib.RangeFunc,
			"reverse": stdlib.ReverseListFunc, "sethaselement": stdlib.SetHasElementFunc,
			"setintersection": stdlib.SetIntersectionFunc, "setproduct": stdlib.SetProductFunc,
			"setsubtract": stdlib.SetSubtractFunc, "setsymmetricdifference": stdlib.SetSymmetricDifferenceFunc,
			"setunion": stdlib.SetUnionFunc, "slice": stdlib.SliceFunc, "sort": stdlib.SortFunc,
			"values": stdlib.ValuesFunc, "zipmap": stdlib.ZipmapFunc,
			"csvdecode": stdlib.CSVDecodeFunc, "jsondecode": stdlib.JSONDecodeFunc, "jsonencode": stdlib.JSONEncodeFunc,
			"formatdate": stdlib.FormatDateFunc, "timeadd": stdlib.TimeAddFunc,
			"can": tryfunc.CanFunc, "try": tryfunc.TryFunc, "convert": typeexpr.ConvertFunc,
			"tobool":   stdlib.MakeToFunc(cty.Bool),
			"tolist":   stdlib.MakeToFunc(cty.List(cty.DynamicPseudoType)),
			"tomap":    stdlib.MakeToFunc(cty.Map(cty.DynamicPseudoType)),
			"tonumber": stdlib.MakeToFunc(cty.Number),
			"toset":    stdlib.MakeToFunc(cty.Set(cty.DynamicPseudoType)),
			"tostring": stdlib.MakeToFunc(cty.String),
		},
	}
}

func quoted(s string) string {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s)
	return strings.TrimRight(b.String(), "\n")
}

func shown(v cty.Value) string {
	ty := v.Type()
	name := typeexpr.TypeString(ty)
	if !v.IsKnown() {
		return "unknown(" + name + ")"
	}
	if v.IsNull() {
		return "null(" + name + ")"
	}
	switch {
	case ty == cty.String:
		return quoted(v.AsString())
	case ty == cty.Bool:
		return fmt.Sprint(v.True())
	case ty == cty.Number:
		s := v.AsBigFloat().Text('f', -1)
		if len(s) > 40 {
			s = s[:40]
		}
		return s
	case ty.IsObjectType() || ty.IsMapType():
		var out []string
		for it := v.ElementIterator(); it.Next(); {
			k, item := it.Element()
			out = append(out, quoted(k.AsString())+":"+shown(item))
		}
		all := "{" + strings.Join(out, ",") + "}"
		if ty.IsMapType() {
			return "map(" + typeexpr.TypeString(ty.ElementType()) + ")" + all
		}
		return all
	default:
		var out []string
		for it := v.ElementIterator(); it.Next(); {
			_, item := it.Element()
			out = append(out, shown(item))
		}
		all := "[" + strings.Join(out, ",") + "]"
		if ty.IsListType() {
			return "list(" + typeexpr.TypeString(ty.ElementType()) + ")" + all
		}
		if ty.IsSetType() {
			return "set(" + typeexpr.TypeString(ty.ElementType()) + ")" + all
		}
		return all
	}
}

func body(b hcl.Body, ctx *hcl.EvalContext) string {
	var attributes hcl.Attributes
	var blocks []string
	if native, ok := b.(*hclsyntax.Body); ok {
		attributes = hcl.Attributes{}
		for name, a := range native.Attributes {
			attributes[name] = a.AsHCLAttribute()
		}
		for _, block := range native.Blocks {
			labels := []string{}
			labels = append(labels, block.Labels...)
			for i, label := range block.Labels {
				labels[i] = quoted(label)
			}
			l := "[" + strings.Join(labels, ",") + "]"
			blocks = append(blocks, block.Type+l+"{"+body(block.Body, ctx)+"}")
		}
	} else {
		attributes, _ = b.JustAttributes()
	}
	var out []string
	for name, a := range attributes {
		v, d := a.Expr.Value(ctx)
		if d.HasErrors() {
			out = append(out, name+"=error")
		} else {
			out = append(out, name+"="+shown(v))
		}
	}
	sort.Strings(out)
	return strings.Join(append(out, blocks...), ";")
}

func one(kind, text string) (line string) {
	ctx := scope()
	defer func() {
		if r := recover(); r != nil {
			line = "error"
		}
	}()
	switch kind {
	case "expressions":
		e, d := hclsyntax.ParseExpression([]byte(text), "", hcl.InitialPos)
		if d.HasErrors() {
			return "error"
		}
		v, d := e.Value(ctx)
		if d.HasErrors() {
			return "error"
		}
		return shown(v)
	case "layout":
		if _, d := hclsyntax.ParseConfig([]byte(text), "", hcl.InitialPos); d.HasErrors() {
			return "error"
		}
		return quoted(string(hclwrite.Format([]byte(text))))
	case "files":
		f, d := hclsyntax.ParseConfig([]byte(text), "", hcl.InitialPos)
		if d.HasErrors() {
			return "error"
		}
		return body(f.Body, ctx)
	default:
		f, d := hcljson.Parse([]byte(text), "")
		if d.HasErrors() {
			return "error"
		}
		return body(f.Body, ctx)
	}
}

// Goes through the cases of a file, with the answers that BinX gives (tests/data). Prints
// what the two say when they differ, or with "all" for every case.
func main() {
	kind, file := os.Args[1], os.Args[2]
	all := len(os.Args) > 3
	whole, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	between, middle := "\n----\n", "\n====\n"
	if kind == "expressions" {
		between, middle = "\n", " ⇒ "
	}
	cases, different := 0, 0
	for _, piece := range strings.Split(string(whole), between) {
		if strings.HasPrefix(piece, "## only here") {
			break
		}
		if piece == "" || strings.HasPrefix(piece, "## ") {
			continue
		}
		text, binx, _ := strings.Cut(piece, middle)
		goes := one(kind, text)
		cases++
		same := goes == binx || goes == "error" && strings.HasPrefix(binx, "error")
		if !same {
			different++
		}
		if all || !same {
			fmt.Printf("%s\n  Go    %s\n  BinX  %s\n", text, goes, strings.ReplaceAll(binx, "\n", "\n        "))
		}
	}
	fmt.Printf("%s: %d cases, %d different\n\n", file, cases, different)
}
