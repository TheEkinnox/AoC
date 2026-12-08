use std::collections::HashMap;
use std::time::Instant;

use utility::{fs::read_lines, solver};

#[cfg(any(debug_assertions, test))]
use {
    itertools::Itertools, // for .unique() and .join()
    std::fmt::Write as FmtWrite,
    std::fs::File,
    std::io::Write as IOWrite,
};

type Point = (i32, i32);

enum Instruction {
    At(Point /*pos*/),
    From(String /*origin*/, Point /*offset*/),
    Between(String /*a*/, String /*b*/),
}

type InstructionList = Vec<(String, Instruction)>;

fn str_to_point(point_str: &str) -> Point {
    let (x, y) = point_str.split_once(",").unwrap();
    (x.parse().unwrap(), y.parse().unwrap())
}

fn add(a: Point, b: Point) -> Point {
    (a.0 - b.0, a.1 - b.1)
}

fn div(a: Point, b: Point) -> Point {
    (a.0 / b.0, a.1 / b.1)
}

fn parse_input(path: &str) -> InstructionList {
    println!("Process input from \"{path}\"");

    let mut instructions = InstructionList::new();

    if let Ok(lines) = read_lines(path) {
        for line in lines {
            let line_str = line.unwrap();
            if line_str.is_empty() {
                continue;
            }

            let split: Vec<&str> = line_str.split_whitespace().collect();
            let instruction = match split.as_slice() {
                [_, "is", "at", pos] => Instruction::At(str_to_point(pos)),
                [_, "is", offset, "from", origin] => {
                    Instruction::From(origin.to_string(), str_to_point(offset))
                }
                [_, "is", "between", a, "and", b] => {
                    Instruction::Between(a.to_string(), b.to_string())
                }
                _ => panic!("Invalid instruction: {line_str}"),
            };

            instructions.push((split[0].to_string(), instruction));
        }
    }

    instructions
}

fn get_pos(instructions: &InstructionList, id: &str) -> Point {
    let (_, instruction) = &instructions.iter().find(|(key, _)| key == id).unwrap();
    match instruction {
        Instruction::At(pos) => *pos,
        Instruction::From(origin, offset) => {
            let from = get_pos(&instructions, origin);
            add(from, *offset)
        }
        Instruction::Between(a, b) => {
            let p1: Point = get_pos(&instructions, a);
            let p2: Point = get_pos(&instructions, b);
            div(add(p1, p2), (2, 2))
        }
    }
}

fn part1(path: &str) {
    let instructions = parse_input(path);
    let (x, y) = get_pos(&instructions, "SHOVEL");
    println!("Result: {x},{y}");
}

type Row = solver::Row<2>;

type System = Vec<Row>;

fn build_system(instructions: &InstructionList) -> System {
    let mut rows: System = System::new();

    for (id, instruction) in instructions.iter() {
        rows.push(match instruction {
            Instruction::At((x, y)) => {
                // id is at pos
                // => id = pos
                Row {
                    equation: HashMap::from([(id.clone(), 1f64)]),
                    result: [*x as f64, *y as f64],
                }
            }
            Instruction::From(origin, (x, y)) => {
                // id is offset from origin
                // => id = origin + offset
                // => id - origin = offset
                Row {
                    equation: HashMap::from([(id.clone(), 1f64), (origin.clone(), -1f64)]),
                    result: [*x as f64, *y as f64],
                }
            }
            Instruction::Between(a, b) => {
                // id is between a and b
                // => id = (a+b)/2
                // => 2id = a+b
                // => 2id - a - b = 0
                Row {
                    equation: HashMap::from([
                        (id.clone(), 2f64),
                        (a.clone(), -1f64),
                        (b.clone(), -1f64),
                    ]),
                    result: [0f64, 0f64],
                }
            }
        });
    }

    rows
}

#[cfg(any(debug_assertions, test))]
fn to_string(system: &[Row]) -> String {
    let ids: Vec<_> = system
        .iter()
        .flat_map(|e| e.equation.keys())
        .unique()
        .collect();

    let mut str = String::new();
    writeln!(str, "{},Pos", ids.iter().join(",")).unwrap();
    for row in system.iter() {
        writeln!(
            str,
            "{},({}; {})",
            ids.iter()
                .map(|id| row.equation.get(*id).unwrap_or(&0f64))
                .join(","),
            row.result[0],
            row.result[1]
        )
        .unwrap();
    }

    str
}

fn part2(path: &str) {
    let instructions = parse_input(path);
    let system = build_system(&instructions);
    let solved = solver::gaussian_elimination(&system);

    #[cfg(debug_assertions)]
    {
        let mut out = File::create("out.csv").unwrap();
        writeln!(out, "//= START SYSTEM =\n{}", to_string(&system)).unwrap();

        writeln!(
            out,
            "\n//= SOLVED SYSTEM =\n{}",
            solved
                .iter()
                .map(|(id, [x, y])| format!("//{id}: ({x}, {y})"))
                .join("\n")
        )
        .unwrap();
    }

    let [x, y] = solved["X"];
    println!("Result: {x},{y}");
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test() {
        // Known system from https://www.storyofmathematics.com/gauss-jordan-elimination/
        let system: System = vec![
            Row {
                equation: HashMap::from([("x".to_string(), 1f64), ("y".to_string(), 2f64)]),
                result: [4f64, 4f64],
            },
            Row {
                equation: HashMap::from([("y".to_string(), -4f64)]),
                result: [2f64, 2f64],
            },
        ];

        println!("= START SYSTEM =\n{}", to_string(&system));

        let solved = solver::gaussian_elimination(&system);
        println!(
            "\n= RESULTS =\n{}",
            solved
                .iter()
                .map(|(id, [x, y])| format!("{id}: ({x}, {y})"))
                .join("\n")
        );

        let expected = HashMap::from([("x", [5f64, 5f64]), ("y", [-0.5f64, -0.5f64])]);
        println!(
            "\n= EXPECTED RESULTS =\n{}",
            expected
                .iter()
                .map(|(id, [x, y])| format!("{id}: ({x}, {y})"))
                .join("\n")
        );

        for (id, val) in solved.iter() {
            assert_eq!(&expected[id.as_str()], val);
        }

        for (id, val) in expected.iter() {
            assert_eq!(&solved[*id], val);
        }
    }
}
