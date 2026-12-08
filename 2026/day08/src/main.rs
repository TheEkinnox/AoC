use std::time::Instant;

#[cfg(debug_assertions)]
use {
    std::fs::File, //
    std::io::Write,
};

use utility::fs::read_lines;

struct Params {
    seed: String,
    start: usize,
    length: usize,
}

fn parse_input(path: &str) -> Params {
    println!("Process input from \"{path}\"");
    let mut lines = read_lines(path).unwrap();

    Params {
        seed: lines
            .next()
            .unwrap()
            .unwrap()
            .split_once(": ")
            .unwrap()
            .1
            .to_string(),
        start: lines
            .next()
            .unwrap()
            .unwrap()
            .split_once(": ")
            .unwrap()
            .1
            .parse()
            .unwrap(),
        length: lines
            .next()
            .unwrap()
            .unwrap()
            .split_once(": ")
            .unwrap()
            .1
            .parse()
            .unwrap(),
    }
}

fn get_step_count(length: usize, seed_length: usize) -> usize {
    // length = seed.len() + (n * (n + 1) / 2)
    // length - seed.len() = n * (n + 1) / 2
    // (length - seed.len()) * 2 = n * (n + 1) = n^2 + n
    // 2(a - b) = n^2 + n
    // n^2 + n - 2(a - b) = 0
    // n = (-1 + sqrt(1^2 - 4(1)(-2(a - b)))) / 2
    // n = (sqrt(1 + 8(a - b)) - 1) / 2
    // n = (sqrt(1 + 8(length - seed.len())) - 1) / 2
    ((((1 + (8 * (length - seed_length))) as f64).sqrt() - 1f64) * 0.5f64).ceil() as usize
}

fn get_length(step_count: usize, seed_length: usize) -> usize {
    seed_length + ((step_count * (step_count + 1)) / 2)
}

fn get_password(params: &Params) -> String {
    let mut pass = params.seed.clone();
    let seed_length = pass.len();
    let full_step_count = get_step_count(params.start + params.length, seed_length);
    let run_length = full_step_count * 2;
    pass.reserve(run_length);

    let run_step_count = get_step_count(run_length, seed_length);
    let full_length = get_length(full_step_count, seed_length);
    let dist_to_end = full_length - params.start;

    let mut backtrack_count = 0;
    let mut sim_length = 0;
    for i in (0..=full_step_count).rev() {
        if sim_length >= dist_to_end {
            break;
        }

        sim_length += i;
        backtrack_count += 1;
    }

    #[cfg(debug_assertions)]
    let mut out = File::create(format!("out_{}_{}.txt", params.seed, params.start)).unwrap();

    #[cfg(debug_assertions)]
    {
        writeln!(
            out,
            "Start: {} | Length: {} | Seed: {pass}",
            params.start, params.length
        )
        .unwrap();
        writeln!(out, "Full step count: {full_step_count} | Full length: {full_length} | Dist. to end: {dist_to_end}").unwrap();
        writeln!(out, "Run length: {run_length} | Run step count: {run_step_count} | Backtrack count: {backtrack_count}\n").unwrap();
    }

    for i in 0..run_step_count {
        let n = i + 1;
        let appended = pass[i..i + n].chars().rev().collect::<String>();
        pass.push_str(&appended);
    }

    let mut new_pass = String::with_capacity(run_length);
    for i in full_step_count - backtrack_count..full_step_count {
        let n = i + 1;
        let appended = pass[i..i + n].chars().rev().collect::<String>();
        new_pass.push_str(&appended);
    }

    let adjusted_start = new_pass.len() - 1 - dist_to_end;

    #[cfg(debug_assertions)]
    {
        writeln!(out, "Last state (step {run_step_count}):\n{pass}\n").unwrap();
        writeln!(
            out,
            "New pass ({} chars):\n{new_pass}\n\nAdjusted start: {adjusted_start}",
            new_pass.len()
        )
        .unwrap();
    }

    new_pass[adjusted_start..adjusted_start + params.length].to_string()
}

fn part1(path: &str) {
    let params = parse_input(path);
    let result = get_password(&params);
    println!("Result: {result}");
}

fn part2(path: &str) {
    let mut params = parse_input(path);
    params.start += 100_000_000_000_000;
    let result = get_password(&params);
    println!("Result: {result}");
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
