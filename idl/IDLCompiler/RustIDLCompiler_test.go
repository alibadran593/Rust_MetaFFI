package IDLCompiler

import (
	"encoding/json"
	"fmt"
	"testing"
)

// ----------------------------------------------------------------------
// Sample Rust inline source
// ----------------------------------------------------------------------

var rustSrc = `pub fn greet(name: String) -> String {
 format!("hi {}", name) }
pub fn say_hello() {
    println!("Hello from Rust!");
}

pub fn div_nums(x: i32, y: i32) -> f32 {
    eprintln!("[rust] entrypoint_callable_div_nums called");
    if y == 0 {
        panic!("Div by zero");
    }
    eprintln!("[rust] entrypoint_callable_div_nums called2");
    (x as f32) / (y as f32)
}
pub fn add_u64(a: u64, b: u64) -> u64 { a + b }
pub fn flip(b: bool) -> bool { !b }

pub fn returns_an_error() {
    panic!("An error from ReturnsAnError");
}
pub fn strlen(s: String) -> u64 {
    s.len() as u64
}
pub fn sum_and_avg(a: i32, b: i32, c: i32) -> (i32, f32) {
    let sum = a + b + c;
    let avg = sum as f32 / 3.0;
    (sum, avg)
}

pub struct Point {
    pub x: i32,
    pub y: i32,
}

impl Point {
    pub fn new(x: i32, y: i32) -> Self {
        Point { x, y }
    }

    pub fn sum(&self) -> i32 {
        self.x + self.y
    }
		
}

pub fn sum_i32(values: Vec<i32>) -> i32 {
    values.iter().copied().sum()
}

pub fn double_i32(values: Vec<i32>) -> Vec<i32> {
    values.into_iter().map(|x| x * 2).collect()
}

`

func dumpIDLAsJSON(t *testing.T, def any) {
	b, err := json.MarshalIndent(def, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal IDL to JSON: %v", err)
	}
	fmt.Printf("IDL JSON:\n%s\n", string(b))
}

// ----------------------------------------------------------------------
// TEST 1: Parse inline Rust source code
// ----------------------------------------------------------------------

func TestRustIDLCompiler_ParseInline(t *testing.T) {
	comp := NewRustIDLCompiler()

	def, _, err := comp.ParseIDL(rustSrc, "inline.rs")
	if err != nil {
		t.Fatalf("Failed parsing Rust inline source: %v", err)
	}

	dumpIDLAsJSON(t, def)
}

// ----------------------------------------------------------------------
// TEST 2: Parse Rust file from disk
// ----------------------------------------------------------------------

func TestRustIDLCompiler_ParseFile(t *testing.T) {
	comp := NewRustIDLCompiler()

	def, _, err := comp.ParseIDL("", "/home/lialibadran/my_github/rust_metaffi/runtime/test/TestRuntime.rs")
	if err != nil {
		t.Fatalf("Failed parsing Rust file: %v", err)
	}

	dumpIDLAsJSON(t, def)
}
