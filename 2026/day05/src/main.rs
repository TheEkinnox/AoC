use std::collections::HashSet;
use std::fs::read_to_string;
use std::slice::Iter;
use std::time::Instant;

use itertools::{Itertools, MultiProduct};

fn parse_input(path: &str) -> Vec<String> {
    println!("Process input from \"{path}\"");

    let mut parsed = Vec::<String>::new();
    let input = read_to_string(path).unwrap();

    let mut start = usize::MAX;
    let mut i = 0;
    for ch in input.as_bytes().iter().map(|b| char::from(*b)) {
        match ch {
            '[' => {
                start = i;
            }
            ']' => {
                debug_assert!(start < i);
                parsed.push(String::from(&input[start..=i]));
                start = usize::MAX;
            }
            _ => {}
        }

        i += 1;
    }

    parsed
}

fn process_button(current: usize, button: &str) -> usize {
    debug_assert!(button.len() > 2);
    debug_assert!(button.starts_with('['));
    debug_assert!(button.ends_with(']'));

    match button {
        "[oct]" => format!("{current:o}").parse().unwrap(),
        "[bksp]" => current / 10,
        _ => {
            let start = 1;
            let end = button.len() - 1;

            if &button[start..=start] == "*" {
                let multiplier: usize = (&button[start + 1..end]).parse().unwrap();
                current * multiplier
            } else if &button[start..=start] == "/" {
                let divider: usize = (&button[start + 1..end]).parse().unwrap();
                current / divider
            } else if let Some(op) = button.find("->") {
                let left: usize = (&button[start..op]).parse().unwrap();
                let right: usize = (&button[op + 2..end]).parse().unwrap();
                format!("{current}")
                    .replace(&format!("{left}"), &format!("{right}"))
                    .parse()
                    .unwrap()
            } else {
                let mut new_val = String::from(&format!("{current}"));
                new_val.push_str(&button[start..end]);
                new_val.parse().unwrap()
            }
        }
    }
}

fn get_options(buttons: &Vec<String>, len: usize) -> MultiProduct<Iter<'_, String>> {
    (0..len).map(|_| buttons).multi_cartesian_product()
}

fn part1(path: &str) {
    let buttons = parse_input(path);
    let mut results = HashSet::<usize>::new();

    for i in 1..=3 {
        for options in get_options(&buttons, i) {
            let mut value = 0;
            for button in &options {
                value = process_button(value, button);
            }

            results.insert(value);
        }
    }

    println!("Result: {}", results.iter().sum::<usize>());
}

fn find_numbers(value: usize, buttons: &Vec<String>, results: &mut HashSet<usize>) {
    if !results.insert(value) {
        return
    }

    for button in buttons {
        let new_val = process_button(value, button);
        if new_val <= 9999 {
            find_numbers(new_val, buttons, results);
        }
    }
}

fn part2(path: &str) {
    let buttons = parse_input(path);
    let mut results = HashSet::<usize>::new();

    find_numbers(0, &buttons, &mut results);
    println!("Result: {}", results.iter().sum::<usize>());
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
