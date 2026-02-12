// //
// //  TestRuntime.rs
// //  A small Rust module used for MetaFFI RustIDLCompiler tests
// //
//
// use std::collections::HashMap;
// use std::time::Duration;
// use std::thread;

// ---------------------------------------------------------------
// Constants and static variables
// ---------------------------------------------------------------
pub const NUMBER_CONST: i32 = 12345;
// pub const FIVE_SECONDS: Duration = Duration::from_secs(5);

pub static mut GLOBAL_COUNTER: i32 = 10;

// ---------------------------------------------------------------
// Simple functions
// ---------------------------------------------------------------

pub fn HelloWorld() {
    println!("Hello from Rust TestRuntime!");
}

pub fn div_nums(x: i32, y: i32) -> f32 {
    if y == 0 {
        panic!("Div by zero");
    }
    (x as f32) / (y as f32)
}
//
// pub fn concat_words(a: String, b: String) -> String {
//     format!("{}{}", a, b)
// }
//
// pub fn join_list(words: Vec<String>) -> String {
//     words.join(",")
// }
//
// pub fn wait_ms(ms: u64) -> Result<(), String> {
//     thread::sleep(Duration::from_millis(ms));
//     Ok(())
// }
//
// pub fn print_many(args: Vec<String>) {
//     println!("{:?}", args);
// }
//
// // ---------------------------------------------------------------
// // Struct + methods
// // ---------------------------------------------------------------
//
// pub struct TestBox {
//     pub name: String,
//     value: i32,
// }
//
// impl TestBox {
//     pub fn new(name: String, value: i32) -> TestBox {
//         TestBox { name, value }
//     }
//
//     pub fn set_value(&mut self, v: i32) {
//         self.value = v;
//     }
//
//     pub fn get_value(&self) -> i32 {
//         self.value
//     }
// }
//
// // ---------------------------------------------------------------
// // Trait + implementation
// // ---------------------------------------------------------------
//
// pub trait KV {
//     fn set(&mut self, key: String, val: String);
//     fn get(&self, key: String) -> Option<String>;
// }
//
// pub struct TestMap {
//     pub name: String,
//     inner: HashMap<String, String>,
// }
//
// impl TestMap {
//     pub fn new() -> TestMap {
//         TestMap {
//             name: "TestMap".to_string(),
//             inner: HashMap::new(),
//         }
//     }
// }
//
// impl KV for TestMap {
//     fn set(&mut self, key: String, val: String) {
//         self.inner.insert(key, val);
//     }
//     fn get(&self, key: String) -> Option<String> {
//         self.inner.get(&key).cloned()
//     }
// }
