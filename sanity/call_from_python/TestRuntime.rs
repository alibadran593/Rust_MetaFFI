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
pub fn greet(name: String) -> String { format!("hi {}", name) }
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
pub fn make_point() -> Point {
    
    Point { x: 7, y: 8 }
}

pub fn sum_i64(values: Vec<i64>) -> i64 {
    values.iter().sum()
}

