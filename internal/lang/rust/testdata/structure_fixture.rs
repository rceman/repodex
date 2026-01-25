struct Foo {
    value: i32,
}

enum Kind {
    A,
}

trait Doer {
    fn run(&self) -> i32;
}

impl Foo {
    pub fn bar(&self) -> i32 {
        1
    }
}

fn top(x: i32) -> i32 {
    x
}

mod inner;

#[cfg_attr(feature = "x", doc = "{")]
pub fn attrs() -> i32 {
    1
}

fn wherey<T>(x: T) -> Result<T, Error>
where T: Clone
{
    x
}

fn comment_braces() {
    // { } in comment
    let s = "{"; /* } */
}

fn somewhere() -> SomewhereType {
    1
}

fn raw() -> &'static str {
    let s = r#"{"#;
    s
}
