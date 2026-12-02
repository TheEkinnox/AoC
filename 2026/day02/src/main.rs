use std::collections::HashMap;
use std::time::Instant;

use std::fs;

const WAYPOINTS: [char; 6] = ['r', 'o', 'y', 'g', 'b', 'v'];

fn parse_input(path: &str) -> String {
    println!("Process input from \"{path}\"");

    fs::read_to_string(path)
        .expect(format!("Unable to read input from  \"{path}\"").as_str())
        .trim()
        .to_string()
}

fn part1(path: &str) {
    let program = parse_input(path);

    let mut distance = 0;
    for c in program.chars() {
        loop {
            distance += 1;
            if c == WAYPOINTS[(distance) % WAYPOINTS.len()] {
                break;
            }
        }
    }

    println!("Result: {distance}");
}

fn part2(path: &str) {
    let program = parse_input(path);
    let mut counts: HashMap<char, i32> = HashMap::new();

    for c in program.chars() {
        *counts.entry(c).or_insert(0) += 1;
    }

    let mut cur_char = 0;
    let mut distance = 0;

    for _ in 0..program.len() {
        let mut max_dist = WAYPOINTS.len();
        while max_dist > 0 {
            let key = (cur_char + max_dist) % WAYPOINTS.len();
            let entry = counts.entry(WAYPOINTS[key]).or_insert(0);
            if *entry > 0 {
                *entry -= 1;
                cur_char = key;
                distance += max_dist;
                break;
            }

            max_dist -= 1;
        }
    }

    println!("Result: {distance}");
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
