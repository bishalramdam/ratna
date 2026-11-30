use std::hint::black_box;

fn main() {
    let limit: i64 = black_box(3_000_000);
    let (mut total, mut n) = (0i64, 0i64);
    while n < limit {
        total += n % 7;
        n += 1;
    }
    println!("{}", total);
}
