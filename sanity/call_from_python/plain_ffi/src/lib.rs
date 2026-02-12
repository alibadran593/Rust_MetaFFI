#[repr(C)]
pub struct Point {
    x: i32,
    y: i32,
}

impl Point {
    pub fn new(x: i32, y: i32) -> Self {
        Self { x, y }
    }
    pub fn sum(&self) -> i32 {
        self.x + self.y
    }
}

#[no_mangle]
pub extern "C" fn point_new_c(x: i32, y: i32) -> *mut Point {
    Box::into_raw(Box::new(Point::new(x, y)))
}

#[no_mangle]
pub extern "C" fn point_sum_c(p: *const Point) -> i32 {
    if p.is_null() { return -1; }
    unsafe { (*p).sum() }
}

#[no_mangle]
pub extern "C" fn point_free_c(p: *mut Point) {
    if p.is_null() { return; }
    unsafe { drop(Box::from_raw(p)); }
}
