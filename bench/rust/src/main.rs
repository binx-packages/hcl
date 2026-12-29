//! The same work as speed.bx, with hcl-rs, and hcl-edit where a file keeps its comments.

use hcl::eval::{Context, Evaluate, FuncArgs, FuncDef, ParamType};
use hcl::{Block, Body, Value};
use hcl_edit::structure::Body as EditBody;
use indexmap::IndexMap;
use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Deserialize, Serialize)]
struct Address {
    number: i64,
    street: String,
}

#[derive(Deserialize, Serialize)]
struct Cafe {
    city: String,
    seats: i64,
    taxes: f64,
    open: bool,
    tags: Vec<String>,
    address: Address,
}

#[derive(Deserialize, Serialize)]
struct Region {
    region: String,
    cafe: IndexMap<String, Cafe>,
}

/// `right` is what the work must give, so that all programs do the same.
fn ms(what: &str, times: u32, right: usize, work: impl Fn() -> usize) {
    let mut best = f64::MAX;
    for _ in 0..5 {
        let start = Instant::now();
        for _ in 0..times {
            assert_eq!(work(), right, "{what}");
        }
        best = best.min(start.elapsed().as_nanos() as f64 / 1e6 / times as f64);
    }
    println!("{what}~Rust~{best}");
}

fn worked_out(body: &Body, ctx: &Context) -> usize {
    let mut count = 0;
    for a in body.attributes() {
        std::hint::black_box(a.expr().evaluate(ctx).unwrap());
        count += 1;
    }
    body.blocks().map(|b: &Block| worked_out(b.body(), ctx)).sum::<usize>() + count
}

fn upper(args: FuncArgs) -> Result<Value, String> {
    Ok(Value::from(args[0].as_str().unwrap().to_uppercase()))
}

fn lower(args: FuncArgs) -> Result<Value, String> {
    Ok(Value::from(args[0].as_str().unwrap().to_lowercase()))
}

fn join(args: FuncArgs) -> Result<Value, String> {
    let words: Vec<&str> = args[1].as_array().unwrap().iter().map(|v| v.as_str().unwrap()).collect();
    Ok(Value::from(words.join(args[0].as_str().unwrap())))
}

fn main() {
    let dir = std::env::args().nth(1).unwrap();
    let text = std::fs::read_to_string(format!("{dir}/main.hcl")).unwrap();
    let plain = std::fs::read_to_string(format!("{dir}/cafes.hcl")).unwrap();

    let mut ctx = Context::new();
    ctx.declare_var(
        "var",
        hcl::value!({
            region = "ca-east"
            seats = [4, 8, 15]
            open = true
            drinks = [{ name = "latte", price = 5 }, { name = "tea", price = 3 }, { name = "mocha", price = 6 }]
        }),
    );
    ctx.declare_func("upper", FuncDef::builder().param(ParamType::String).build(upper));
    ctx.declare_func("lower", FuncDef::builder().param(ParamType::String).build(lower));
    ctx.declare_func("join", FuncDef::builder().param(ParamType::String).param(ParamType::array_of(ParamType::String)).build(join));

    ms("Read a file of 660 KB", 2, 1000, || hcl::parse(&text).unwrap().blocks().count());
    let body = hcl::parse(&text).unwrap();
    ms("Work out its 11,001 values", 2, 11_001, || worked_out(&body, &ctx));

    let mut list = Context::new();
    list.declare_var("numbers", (0..10_000).collect::<Vec<i64>>());
    let e: hcl::Expression = r#"[for n in numbers : "n${n * 2 + 1}" if n % 3 == 0]"#.parse().unwrap();
    ms("A `for` over 10,000 numbers", 5, 3334, || e.evaluate(&list).unwrap().as_array().unwrap().len());

    ms("Fill a type with 1,000 blocks", 2, 1000, || hcl::from_str::<Region>(&plain).unwrap().cafe.len());

    let change = || {
        let mut body: EditBody = plain.parse().unwrap();
        for block in body.get_blocks_mut("cafe") {
            if block.labels[0].as_str() == "c500" {
                *block.body.get_attribute_mut("seats").unwrap().value_mut() = 99.into();
            }
        }
        body.to_string().len()
    };
    ms("Open, change one value, write", 2, change(), change);

    let region: Region = hcl::from_str(&plain).unwrap();
    let size = hcl::to_string(&region).unwrap().len();
    ms("Write 1,000 blocks from a type", 2, size, || hcl::to_string(&region).unwrap().len());
}
