use std::time::Instant;

use utility::fs::read_char_grid;
use utility::CharGrid;

fn parse_input(path: &str) -> CharGrid {
    println!("Process input from \"{path}\"");

    read_char_grid(path)
}

fn is_tree(grid: &CharGrid, x: usize, y: usize) -> bool {
    x < grid[0].len() && y < grid.len() && grid[y][x] == '#'
}

fn part1(path: &str) {
    let grid = parse_input(path);
    let mut count = 0;

    let height = grid.len();
    let width = grid[0].len();
    for y in 0..height - 1 {
        for x in 0..width - 1 {
            if is_tree(&grid, x, y) {
                let max_dist = std::cmp::min(width - x, height - y);
                for dist in 1..max_dist {
                    if !is_tree(&grid, x + dist, y)
                        || !is_tree(&grid, x, y + dist)
                        || !is_tree(&grid, x + dist, y + dist)
                    {
                        continue;
                    }

                    count += 1;
                }
            }
        }
    }

    println!("Result: {count}");
}

fn part2(path: &str) {
    let grid = parse_input(path);
    let mut count = 0;

    let height = grid.len();
    let width = grid[0].len();
    for y in 0..height - 1 {
        for x in 0..width - 1 {
            if is_tree(&grid, x, y) {
                for y_dist in 0..(height - y) {
                    for x_dist in 1..(width - x) {
                        if x_dist == 0 && y_dist == 0
                            || y_dist > x
                            || !is_tree(&grid, x + x_dist, y + y_dist)
                            || !is_tree(&grid, x - y_dist, y + x_dist)
                            || !is_tree(&grid, x + x_dist - y_dist, y + y_dist + x_dist)
                        {
                            continue;
                        }

                        count += 1;
                    }
                }
            }
        }
    }

    println!("Result: {count}");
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
