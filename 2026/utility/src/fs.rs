use crate::CharGrid;

use std::fs::File;
use std::io::{self, BufRead};
use std::path::Path;

pub fn read_lines<P: AsRef<Path>>(filename: P) -> io::Result<io::Lines<io::BufReader<File>>> {
    let file = File::open(filename)?;
    Ok(io::BufReader::new(file).lines())
}

pub fn read_char_grid(filename: &str) -> CharGrid {
    let mut grid = CharGrid::new();

    if let Ok(lines) = read_lines(filename) {
        for line in lines {
            let line_str = line.unwrap();
            if line_str.is_empty() {
                continue;
            }

            debug_assert!(grid.is_empty() || line_str.len() == grid[0].len());
            grid.push(
                line_str
                    .as_bytes()
                    .iter()
                    .map(|byte| char::from(*byte))
                    .collect(),
            );
        }
    }

    grid
}
