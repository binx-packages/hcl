# hcl

Reads, works out, changes and writes HCL, for [BinX](https://binx-lang.org). HCL is the language of Terraform, Packer and Nomad files: settings that people write by hand, with variables, functions and comments.

```hcl
# The cafes that open this summer.
city = "Montreal"

cafe "plateau" {
  seats  = 24
  street = "avenue du Mont-Royal"
}

cafe "verdun" {
  street = "rue Wellington"
}
```

```binx
import hcl

type Cafe {
  name: String
  seats: Int = 20
  street: String
}

type Settings {
  city: String
  cafe: List[Cafe]
}

let settings: Settings = hcl.decode(text)
settings.cafe[0].name      // "plateau"
settings.cafe[1].seats     // 20

let doc = hcl.open(text).set("cafe.verdun.seats", 30)
doc.text()                 // the same file, with one line more
```

- **All of HCL 2**, and its JSON form: expressions, templates, `for`, `[*]`, `<<-EOT`, `dynamic` blocks.
- **Your own types**, filled at once. Mistakes have a line, a column and what to do.
- **Changes keep the comments** and the layout. `format` gives the layout of `terraform fmt`.
- **102 functions**, off until you allow them. Adding your own takes one line.
- **Safe with files of strangers**: size, depth and work have limits from the start.
- **No permission**: it can't open a file or a connection.

## Installing

```sh
binx add github.com/binx-packages/hcl
```

## Contents

- [When to use it](#when-to-use-it)
- [Into your own types](#into-your-own-types)
- [Variables and functions](#variables-and-functions)
- [Your own functions](#your-own-functions)
- [Part by part](#part-by-part)
- [By a shape](#by-a-shape)
- [Changing a file](#changing-a-file)
- [Writing a file](#writing-a-file)
- [Layout](#layout)
- [JSON](#json)
- [When something is wrong](#when-something-is-wrong)
- [Values not known yet](#values-not-known-yet)
- [Files of strangers](#files-of-strangers)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Speed](#speed)
- [Limits](#limits)
- [Tests](#tests)

## When to use it

| You want | Take |
|---|---|
| To read or change files of Terraform, Packer or Nomad | this package |
| Settings with variables, sums and functions in them | this package |
| Settings with plain values | [toml](https://github.com/binx-packages/toml): it's simpler for people |
| Data between programs | BinX's own `json` |

Think of a file in `config/` of Laravel, but safe: a file can compute, and only with what you give it.

## Into your own types

| Function | Gives |
|---|---|
| `hcl.decode(text)` | Your type |
| `hcl.decode_with(text, scope)` | The same, with [variables and functions](#variables-and-functions) |
| `hcl.decode_body(body, scope)` | Your type from a body: a file read with other settings, or one block |
| `hcl.decode_body_with(body, scope, how)` | The same, with settings (below) |
| `hcl.decode_value(v)` | Your type from one value |

An attribute fills the field with its name. A block does it like this:

| In the file | In your type |
|---|---|
| `address { ... }` | `address: Address`, or `address: Address?` when it can be missing |
| Many `cafe { ... }` | `cafe: List[Cafe]`. One block fills a list too |
| `cafe "plateau" { ... }` | The label fills the field `name` |
| `cafe "plateau" { ... }` | `cafe: Map[String, Cafe]`: by the label |
| `resource "disk" "main" { ... }` | The labels fill `type` and `name`, or `Map[String, Map[String, Resource]]` |

A field with a default, or `T?`, may be missing. A name that the type doesn't have is a mistake, so nobody loses an hour to `seat = 24`.

The settings are `hcl.Filling(...)`:

| Setting | Default | What it does |
|---|---|---|
| `allow_unknown` | `false` | Leaves out names that the type doesn't have |
| `dashes` | `false` | `max-size` fills the field `max_size` |
| `rename` | `{}` | Other names: `{"type": "kind"}` |
| `labels` | `{}` | Which fields the labels fill: `{"cafe": ["city", "name"]}` |

## Variables and functions

A file may use nothing until you allow it. That is a `scope`:

```binx
let scope = hcl.scope()
  .set("gst", 0.05)
  .set("shop", {"city": "Laval"})
  .allow(["upper", "max"])

hcl.evaluate("10 * (1 + gst)", scope)          // 10.5
hcl.evaluate("upper(shop.city)", scope)        // "LAVAL"
hcl.render("Hello $\{shop.city}!", scope)       // "Hello Laval!"
```

| On a scope | What it does |
|---|---|
| `set(name, value)` | A variable: a text, a number, a list, a Map or one of your types |
| `value(name, v)` | The same with an `hcl.Value` |
| `unknown(name, type)` | A variable whose value [isn't known yet](#values-not-known-yet) |
| `standard()` | Allows all 102 functions |
| `allow([...])`, `without([...])` | Allows some, or takes some away. The editor lists the names |
| `function(f)`, `functions(list)` | [Your own functions](#your-own-functions) |
| `limit(steps)` | How much [work](#files-of-strangers) one evaluation may do |
| `variable_names()`, `function_names()` | What it has |

The functions, by subject. They answer as in Terraform:

| Subject | Functions |
|---|---|
| Numbers | `abs` `ceil` `floor` `int` `log` `max` `min` `parseint` `pow` `signum` `sum` |
| Texts | `chomp` `endswith` `format` `formatlist` `indent` `join` `lower` `regex` `regexall` `regexreplace` `replace` `split` `startswith` `strcontains` `strlen` `strrev` `substr` `templatestring` `title` `trim` `trimprefix` `trimspace` `trimsuffix` `upper` |
| Lists, sets, maps | `alltrue` `anytrue` `chunklist` `coalesce` `coalescelist` `compact` `concat` `contains` `distinct` `element` `flatten` `hasindex` `index` `keys` `length` `lookup` `matchkeys` `merge` `one` `range` `reverse` `sethaselement` `setintersection` `setproduct` `setsubtract` `setsymmetricdifference` `setunion` `slice` `sort` `transpose` `values` `zipmap` |
| Encodings and sums | `base64decode` `base64encode` `base64gzip` `base64sha256` `base64sha512` `csvdecode` `jsondecode` `jsonencode` `md5` `sha1` `sha256` `sha512` `urldecode` `urlencode` `uuidv5` |
| Dates | `formatdate` `timeadd` `timecmp` |
| Networks | `cidrcontains` `cidrhost` `cidrnetmask` `cidrsubnet` `cidrsubnets` |
| Types and mistakes | `can` `convert` `issensitive` `nonsensitive` `sensitive` `tobool` `tolist` `tomap` `tonumber` `toset` `tostring` `try` |

**Numbers are exact.** `0.1 + 0.2` is `0.3`, and `pow(2, 64)` has all its digits. Only `10 / 3` has to stop somewhere.

**`sensitive`** puts a mark on a value. What is made from it has the mark too: `v.marks()`.

## Your own functions

```binx
let taxes = hcl.function("with_taxes", fn(given) => hcl.value_of(given.decimal(0) * 1.14975))
  .takes("price", hcl.NUMBER)
  .gives(hcl.NUMBER)

hcl.evaluate("with_taxes(100)", hcl.scope().function(taxes))     // 114.975
```

| On a function | What it does |
|---|---|
| `takes(name, type)` | One more argument. A wrong one is refused before your code runs |
| `optional(name, type)` | One that may be missing. `given.len()` says how many came |
| `takes_null(name, type)` | One that may be `null` |
| `repeated(name, type)` | Any number of them, at the end |
| `takes_expression(name)` | One that isn't worked out: `given.evaluate(i)` does it, or not |
| `gives(type)` | The type of the answer |

Types are `hcl.STRING`, `hcl.NUMBER`, `hcl.BOOL`, `hcl.ANY`, and `hcl.ListType(hcl.STRING)`, `hcl.SetType(...)`, `hcl.MapType(...)`.

A **file can write functions** too, in blocks of a kind that you choose:

```hcl
function "slug" {
  params = [name]
  result = replace(lower(name), " ", "-")
}

page = slug("Vieux Port")
```

```binx
let written = hcl.written_functions(hcl.parse(text), "function")
let scope = hcl.scope().standard().functions(written.functions)
written.rest.attribute("page")      // written.rest is the file without those blocks
```

## Part by part

`hcl.parse(text)` gives a `Body`, when you don't know what a file has:

```binx
let file = hcl.parse(text)
for cafe in file.blocks()? {
  print("{cafe.kind} {cafe.label(0)}, {cafe.span().text()}")     // cafe plateau, line 4, column 1
}
```

| On a body | Gives |
|---|---|
| `attributes()`, `blocks()` | All of them, in the order of the file |
| `attribute(name)` | One attribute, or `none`: its `name`, its `value` (an expression) and `span()` |
| `blocks_of(kind, labels)` | The blocks of a kind, with this many labels |
| `only_attributes()` | The attributes, and a failure when there are blocks |
| `content(schema)` | What a [schema](#a-schema) names, and a failure for the rest |
| `partial(schema)` | The same, and the rest as a body of its own |
| `merged(other)` | Two files as one |
| `expand(scope)` | The body with its `dynamic` blocks written out |
| `blocks_at(line, column)`, `attribute_at(line, column)` | What stands there: for an editor |
| `refuse(message)` | A failure with the place of this body |

An **expression** can be asked before it has a value:

```binx
let price = hcl.parse_expression("var.price * (1 + tax)")
price.variables()                                                  // var.price and tax
price.evaluate(hcl.scope().set("var", {"price": 100}).set("tax", 0.05))     // 105
```

| On an expression | Gives |
|---|---|
| `evaluate(scope)`, `value()` | What it gives, with a scope or without one |
| `kind()`, `parts()`, `operator()` | What it is: `hcl.CallKind`, `hcl.ListKind`, ... and the expressions in it |
| `variables()`, `functions()` | What it needs |
| `path()`, `keyword()` | `aws.montreal` or `public` as names, when that is all it is |
| `list()`, `pairs()`, `call()` | The parts of `[...]`, `{...}` and `f(...)`, without working them out |
| `type()` | A type as Terraform writes it: `list(string)`, `object({ a = optional(number, 5) })` |
| `text()`, `span()`, `refuse(message)` | How it's written, where, and a failure with that place |

### A schema

```binx
let schema = hcl.schema().required("city").optional("seats").block("cafe", ["name"])
let content = hcl.parse(text)?.content(schema)
content.blocks_of("cafe").len()      // 2
```

## By a shape

A `Shape` describes a body while the program runs, and reads it into one `hcl.Value`. Use it when the names come from a plugin or from a setting. For names that you know when you write the program, a type is shorter.

```binx
let cafe = hcl.shape()
  .required("street", hcl.STRING)
  .default("seats", hcl.NUMBER, hcl.value_of(20))

let shape = hcl.shape().required("city", hcl.STRING).block_map("cafe", ["name"], cafe)
let v = shape.read(hcl.parse(text), hcl.scope())
hcl.json_of(v)      // {"cafe":{"plateau":{"seats":24, ...
```

| On a shape | What it does |
|---|---|
| `required`, `optional`, `default` | An attribute and its type |
| `label(name)`, `constant(name, v)` | The label of the block; a value that is always there |
| `block(kind, shape)` | One block, or null |
| `block_list`, `block_map`, `block_object`, `block_attributes` | Many blocks: as a list, by their labels, or attributes with any names |
| `blocks(kind, how, shape)` | The same, with an enum: `hcl.AsList`, `hcl.AsSet`, `hcl.AsTuple`, ... |
| `between(least, most)` | How many blocks there may be |
| `named(name)`, `then(change)` | Another name for the last one; a check or a change of your own |
| `variables(body)` | What a file needs, before you have it |

## Changing a file

`hcl.open(text)` gives a document. Each change gives a new one:

```hcl
# Where the servers are.
region = "ca-east" # Montreal

server "web" {
  size  = "small" # enough for now
  ports = [80]
}
```

| Change | What becomes different |
|---|---|
| `doc.set("server.web.size", "large")` | `size  = "large" # enough for now` |
| `doc.set("server.web.count", 3)` | A new line `count = 3` in the block |
| `doc.set_hcl("region", "var.region")` | `region = var.region # Montreal` |
| `doc.push("server.web.ports", 443)` | `ports = [80, 443]` |
| `doc.insert("server.web.ports", 0, 22)` | `ports = [22, 80]` |
| `doc.remove("server.web")` | The block goes, with the comment above it |
| `doc.rename("server.web.size", "type")` | `type  = "small" # enough for now` |
| `doc.set_labels("server.web", ["api"])` | `server "api" {` |
| `doc.add_block("server", ["images"])` | An empty block at the end. `add_block_in` puts it in another block |
| `doc.add_block_with("server", ["images"], {"size": "small"})` | A block with values |
| `doc.append("a = 1")` | HCL as you write it, at the end |
| `doc.clear("server.web")` | The block stays, empty |
| `doc.set_comment("region", "Laval")` | `region = "ca-east" # Laval` |
| `doc.set_comment_above("region", "In Canada.")` | `# In Canada.` on the line above |
| `doc.rename_variable("var.region", "var.place")` | Everywhere in the file, in templates too |
| `doc.rewrite(change)` | Calls your function with each expression: a text it gives takes its place |
| `doc.format()` | The usual [layout](#layout) |

A **path** has names with points between them, and numbers: `server.web.size`, `cafe[0].seats`, `open[-1]`, `prices["café au lait"]`.

`doc.text()` is the file, `doc.body()` is what `parse` gives, and `doc.at(path)` looks at one place:

```binx
let size = doc.at("server.web.size")
size.text()             // "small"
size.comment()          // "enough for now"
size.exists()           // true
doc.has("server.db")    // false
```

It also has `int()`, `float()`, `bool()`, `value()`, `expression()`, `block()`, `hcl()`, `span()` and `comment_above()`.

A file with the layout of `terraform fmt` has it after a change too. In another file, only the new letters are new.

## Writing a file

```binx
let how = hcl.Writing(blocks: {"cafe": hcl.AsBlocks(["name"])})
hcl.encode_with(settings, how)
```

With the settings of the first example, this gives:

```hcl
city = "Montreal"

cafe "plateau" {
  seats  = 24
  street = "avenue du Mont-Royal"
}

cafe "verdun" {
  seats  = 20
  street = "rue Wellington"
}
```

`hcl.encode(value)` writes attributes only, `hcl.write_value(value)` one value, and `hcl.open("")` starts an empty document.

| Setting of `hcl.Writing` | Default | What it does |
|---|---|---|
| `indent` | 2 | Spaces for each level |
| `blocks` | `{}` | Which fields are blocks. `hcl.AsBlocks(["name"])`: that field is the label. `hcl.AsBlocks(by_key: 1)`: the keys of a Map are |
| `width` | 80 | A longer list gets a line for each item |
| `long_texts` | `true` | Texts of many lines become `<<-EOT` |
| `templates` | `false` | Keeps `${...}` in your texts as a template |

**`${` in your texts is only a text**, unless you ask otherwise. So a name that a visitor typed can't bring an expression into your file.

## Layout

`hcl.format(text)` does what `terraform fmt` does: two spaces for each level, and `=` signs and comments below each other. It also changes the older ways to write, as Terraform does: `"${city}"` becomes `city`.

`hcl.format_with(text, hcl.Layout(indent: 4, clean_up: false))` takes other spaces, and changes spaces only.

## JSON

Terraform reads `main.tf.json` too. The same functions do:

```binx
let body = hcl.parse_with('{"city": "Laval", "cafe": {"centre": {"street": "${road}"}}}', hcl.Reading(syntax: "json"))
let settings: Settings = hcl.decode_body(body, hcl.scope().set("road", "rue Principale"))
settings.cafe[0].street      // "rue Principale"
```

`hcl.to_json(text)` goes the other way: a native file as `.tf.json`. Comments are lost, because JSON has none.

## When something is wrong

Every failure is `Invalid`. It names all the mistakes, not only the first one:

| In the file | The message |
|---|---|
| `seat = 24` | ``line 5, column 3: there's no attribute `seat` here: did you mean `seats`?`` |
| `seats = "many"` | ``line 5, column 12: `seats` must be a whole number, and this is the string "many"`` |
| No `street` | ``line 4, column 1: `street` is required, and it isn't here`` |
| `city = cty` | ``line 2, column 8: there's no variable `cty`: did you mean `city`?`` |
| `city = Montreal` | ``line 2, column 8: there are no variables here, so `Montreal` means nothing: a text goes in quotes`` |

`hcl.explain(text, e)` adds the lines, to show to a person:

```
line 5, column 3: there's no attribute `seat` here: did you mean `seats`?
  |
5 |   seat   = 24
  |   ^
```

`e.fields["line"]`, `e.fields["column"]` and `e.fields["problem"]` have the same apart, `e.fields["count"]` says how many there are, and the second one is in `"line_2"` and so on. `hcl.Reading(file: "main.hcl")` puts the name of the file in front.

## Values not known yet

Terraform checks a file before a server has its address. This package can too:

```binx
let scope = hcl.scope().unknown("address", hcl.STRING).standard()
hcl.evaluate("\"http://$\{address}/\"", scope)?.is_known()      // false
hcl.evaluate("address == \"\" ? 1 : 2", scope)?.is_known()    // false
hcl.evaluate("address.city", scope)                             // a failure: a string has no `city`
```

What is made from an unknown value is unknown, with its type when that is clear. `decode` needs all of them: it says which one isn't known.

## Files of strangers

A file can't stop the program, and can't take the memory or the processor:

| Setting | Default | What it limits |
|---|---|---|
| `hcl.Reading(size: ...)` | 64 MB | How long a text may be |
| `hcl.Reading(depth: ...)` | 200 | How deep blocks, lists, brackets and calls stand in each other |
| `hcl.Reading(faults: ...)` | 100 | After how many mistakes reading stops |
| `scope.limit(...)` | 3,000,000 | The steps of one evaluation: a value looked at, or 8 bytes of text made |

Work is counted *before* it's done. `range(1e18)`, four loops in each other over a thousand numbers, or a text that doubles forty times is refused at once, or after the steps it may take. `try` and `can` can't hide it.

The body of a web request may hold bytes that aren't UTF-8: reading it fails with `Invalid`, as any other mistake in a file.

`parse_with`, `open_with`, `parse_expression_with` and `parse_template_with` take a `Reading`.

## Compared with Go and Rust

With HashiCorp's [hcl/v2](https://github.com/hashicorp/hcl) 2.26.0 (and [go-cty](https://github.com/zclconf/go-cty) 1.20.1), and Rust's [hcl-rs](https://docs.rs/hcl-rs) 0.20 with [hcl-edit](https://docs.rs/hcl-edit) 0.10.

| | hcl (BinX) | Go | Rust |
|---|---|---|---|
| Native syntax | yes | yes | yes |
| JSON syntax | reads and writes | reads | no |
| Into your own types | yes | `gohcl`, a tag on each field | serde |
| By a described shape | `Shape` | `hcldec` | no |
| Variables and functions of your own | yes | yes | yes |
| Ready functions | 102 | about 80 in go-cty, you add each by name | none |
| Values not known yet | yes, less exact | yes, with what is known of them | no |
| Marks, as `sensitive` | yes | yes | no |
| `dynamic` blocks | yes | `ext/dynblock` | no |
| Types written in a file | yes | `ext/typeexpr` | no |
| Functions written in a file | yes | `ext/userfunc` | no |
| All mistakes at once | yes | yes | the first |
| Changes that keep comments | yes | `hclwrite` | hcl-edit |
| Paths, as `server.web.size` | yes | no | no |
| Lists and objects changed inside | yes | by tokens | yes |
| Layout of `terraform fmt` | yes, all of it | the spaces: `hclwrite.Format` | no |
| Numbers | exact | 512 bits | 64 bits |
| A limit on work | yes | no | no |

**Where the answers differ from Go's, it's on purpose.** `1/0` and `log(0, 10)` are failures, not infinity. The numbers are exact, so `format("%.1f", 2.55)` is `2.6`. A name that a JSON file sets twice is refused. Mistakes in a part that doesn't run, as the text of an empty loop, may go unseen; others that Go only finds later are said at once. `interop/run.sh` prints every one of them.

## Speed

On an Apple M1 with macOS, in milliseconds: less is better. Two files of 1,000 blocks (`bench/files.py`): one of 660 KB as Terraform has them, with variables, functions and templates, and one of 179 KB with plain values. "Tuned" is `binx build --unchecked`. The best of three runs, taking turns: `bench/run.sh`. Other programs were running, on 8 cores (a load of 4.5 at the start and 4.7 at the end).

| ms | hcl | hcl (tuned) | Go | Rust |
|---|---|---|---|---|
| Read a file of 660 KB | 16.7 | 16.3 | 84.8 | 21.6 |
| Work out its 11,001 values | 13.8 | 13.7 | 24.2 | 14.7 |
| A `for` over 10,000 numbers | 5.1 | 5.1 | 81.8 | 6.3 |
| Fill a type with 1,000 blocks | 17.8 | 17.5 | 33.5 | 7.0 |
| Fill it from JSON | 17.4 | 17.7 | 23.9 | - |
| Open, change one value, write | 18.5 | 17.9 | 60.1 | 4.3 |
| Lay it out as `terraform fmt` | 44.6 | 42.3 | 80.2 | - |
| Write 1,000 blocks from a type | 11.4 | 11.1 | 36.0 | 2.9 |

Go 1.25.4, Rust 1.100.1. The honest reading:

- **Reading and working out** are as fast as in Rust or a little faster, and 1.8 to 16 times faster than in Go.
- **Everything is faster than in Go**, from 1.4 times (filling from JSON) up.
- **Filling and writing your own types are slower than in Rust**, 2.5 and 4 times. Rust's serde writes the code for each type when it compiles. This package goes through JSON, and then looks which names the type didn't take.
- **Changing a value is 4 times slower than in Rust.** hcl-edit writes the new value and is done. This package reads the file again, so that a change can't break it, and puts the `=` signs below each other again.

## Limits

What this package doesn't do, and why:

- **What is known of an unknown value.** Go keeps "not null" or "starts with http". Here an unknown value has only its type, and sometimes only `any`.
- **`dynamic` with an unknown `for_each`** is a failure, because nobody knows how many blocks it makes.
- **Values that hold something of the program** (`cty.Capsule`), and `ext/transform` for bodies. A `Function` can keep what it needs, and `rewrite` changes a file.
- **Functions that need more than their arguments**: `file`, `templatefile`, `timestamp`, `uuid`, `bcrypt`. The package has no permission for files, the clock or chance. Add yours with `hcl.function`. `yamldecode` and `yamlencode` aren't here either, so that the package doesn't bring a YAML reader to everyone.
- **Dates** in `timeadd` and `formatdate` go from 1678 to 2261, as BinX's own.
- **One layout differs from `terraform fmt`**: `"${city # why\n}"`, a comment inside of `${}`. Here the value gets brackets and the comment stays in them; there the comment goes behind the value.
- **`open` is for the native syntax only.** JSON has no comments to keep.
- **Each change reads the file again.** A hundred changes to a file of 180 KB take about a second. Put what belongs together in one `add_block_with` or `set`.
- **A type that holds itself** (blocks in blocks of their own kind) goes 200 levels deep.
- **`Bytes`, and enums with fields, in your types.** BinX's `json` fills the types, and it doesn't read these.
- **Comments as part of the tree.** `at(path)` gives the one above and the one behind. Others stay in the file, and can't be asked for.
- **A file is read whole**, not piece by piece, as in Go and Rust.

## Tests

`./test.sh` runs the tests and requires every line of the package to run.

- **2,040 cases** with their answers, one file for each subject: `tests/data`. `interop/run.sh` asks HashiCorp's library the same, and `interop/run.sh 7 4000` asks it 4,000 more of each kind, made by chance.
- **Files that want harm**, in processes with 512 MB: a megabyte of each sign, names by the thousand, loops in loops, every function with values that go wrong (over 40,000 calls).
- **This README's examples.**

`bench/run.sh` measures the speed again.

## License

[Apache License, Version 2.0](LICENSE). No code or test file of HashiCorp's library is in here: see [NOTICE](NOTICE).
