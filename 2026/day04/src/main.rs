use std::time::Instant;

use utility::fs::read_lines;

fn parse_input(path: &str) -> Vec<String> {
    println!("Process input from \"{path}\"");

    let mut parsed = Vec::<String>::new();

    if let Ok(lines) = read_lines(path) {
        for line in lines {
            let line_str = line.unwrap();
            if line_str.is_empty() {
                continue;
            }

            parsed.push(line_str);
        }
    }

    parsed
}

fn get_min_cost(barcode: &str) -> (String, usize) {
    if barcode.is_empty() {
        return (String::from(barcode), 0);
    }

    for cost in 1..barcode.len() {
        let mut seq = String::from(&barcode[..cost]);
        let mut found = true;
        unsafe {
            for i in 0..barcode.len() {
                let bar_char = barcode.chars().nth(i).unwrap();
                let seq_byte = &mut seq.as_bytes_mut()[i % cost];
                let seq_char = char::from(*seq_byte);
                if bar_char != seq_char {
                    if seq_char == '?' {
                        *seq_byte = bar_char as u8;
                    } else if bar_char != '?' {
                        found = false;
                        break;
                    }
                }
            }
        }

        if found {
            return (seq, cost);
        }
    }

    (String::from(barcode), barcode.len())
}

fn part1(path: &str) {
    let barcodes = parse_input(path);
    let mut total = 0;

    for barcode in &barcodes {
        let (_seq, cost) = get_min_cost(&barcode);
        #[cfg(debug_assertions)]
        println!("Barcode: \"{barcode}\" | Sequence: \"{_seq}\" | Cost: {cost} | Total: {total}");
        total += cost;
    }

    println!("Result: {total}");
}

fn part2(path: &str) {
    let barcode = parse_input(path).join("");

    let (_seq, cost) = get_min_cost(&barcode);
    #[cfg(debug_assertions)]
    println!("Barcode: \"{barcode}\" | Sequence: \"{_seq}\" | Cost: {cost})");

    println!("Result: {cost}");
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
