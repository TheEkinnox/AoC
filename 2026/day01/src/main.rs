use std::collections::HashMap;
use std::time::Instant;

use utility::fs::read_lines;

fn parse_input(path: &str) -> HashMap<i32, i32> {
    println!("Process input from \"{path}\"");

    let mut counts: HashMap<i32, i32> = HashMap::new();

    if let Ok(lines) = read_lines(path) {
        let mut line_number = 0;
        for line in lines {
            let line_str = line.unwrap();
            if !line_str.is_empty() {
                let id = line_str
                    .parse()
                    .expect(format!("[parseInput][line {}]", line_number).as_str());
                *counts.entry(id).or_insert(0) += 1;
            }

            line_number += 1;
        }
    }

    counts
}

fn part1(path: &str) {
    let ids = parse_input(path);

    let mut sorted_ids: Vec<_> = ids.iter().collect();
    sorted_ids.sort_by(|a, b| b.1.cmp(a.1));

    let mut result = 1;
    for i in 0..3 {
        result *= sorted_ids[i].0;
    }

    println!("Result: {}", result);
}

fn part2(path: &str) {
    let ids = parse_input(path);

    let mut sorted_ids: Vec<_> = ids.iter().collect();
    sorted_ids.sort_by(|a, b| a.1.cmp(b.1));

    let mut result = 1;
    for i in 0..3 {
        result *= sorted_ids[i].0;
    }

    println!("Result: {}", result);
}

fn main() {
    {
        println!("= Part 1 =");
        let start = Instant::now();
        part1("./input.txt");
        println!("Elapsed time: {:.2?}\n", start.elapsed());
    }

    {
        println!("= Part 2 =");
        let start = Instant::now();
        part2("./input.txt");
        println!("Elapsed time: {:.2?}", start.elapsed());
    }
}
