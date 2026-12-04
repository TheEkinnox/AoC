use std::time::Instant;

use utility::fs::read_lines;

fn parse_input(path: &str) -> Vec<i32> {
    println!("TODO: Process input from \"{path}\"");

    let mut parsed = Vec::<i32>::new();

    if let Ok(lines) = read_lines(path) {
        let mut line_number = 0;
        for line in lines {
            let line_str = line.unwrap();
            if line_str.is_empty() {
                continue;
            }

            let parse_result = line_str
                .parse()
                .expect(format!("[parseInput][line {}]", line_number).as_str());
            parsed.push(parse_result);
            line_number += 1;
        }
    }

    parsed
}

fn part1(path: &str) {
    let parsed = parse_input(path);
    let result = parsed.iter().sum::<i32>();
    println!("Result: {result}");
}

fn part2(path: &str) {
    let parsed = parse_input(path);
    let result = parsed.iter().sum::<i32>();
    println!("Result: {result}");
}

fn main() {
    {
        println!("= Part 1 =");
        let start = Instant::now();
        part1("./ex.txt");
        println!("Elapsed time: {:.2?}\n", start.elapsed());
    }

    {
        println!("= Part 2 =");
        let start = Instant::now();
        part2("./ex2.txt");
        println!("Elapsed time: {:.2?}", start.elapsed());
    }
}
