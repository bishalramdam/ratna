use std::hint::black_box;

fn main() {
    let numbers: Vec<i64> = (1..=black_box(200_000)).collect();
    let squares: Vec<i64> = numbers.iter().map(|n| n * n).collect();
    let evens: Vec<i64> = squares.into_iter().filter(|n| n % 2 == 0).collect();
    println!("{}", evens.iter().sum::<i64>());
}
