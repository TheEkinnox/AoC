use std::collections::{HashMap, HashSet};
use std::time::Instant;

use petgraph::algo::dijkstra;
use petgraph::graphmap::UnGraphMap;

use utility::fs::read_lines;

type LightMap = HashMap<u32 /*id*/, HashSet<u32> /*connections*/>;

fn parse_input(path: &str) -> LightMap {
    println!("Process input from \"{path}\"");

    let mut lights = LightMap::new();

    if let Ok(lines) = read_lines(path) {
        for line in lines {
            let line_str = line.unwrap();
            if line_str.is_empty() {
                continue;
            }

            let dash = line_str.find('-').unwrap();
            let id = line_str[..dash].parse::<u32>().unwrap();
            let connections = line_str[dash + 1..]
                .trim()
                .split(',')
                .map(|s| s.parse::<u32>().unwrap());

            for connection in connections {
                lights
                    .entry(id)
                    .or_insert(HashSet::new())
                    .insert(connection);
                lights
                    .entry(connection)
                    .or_insert(HashSet::new())
                    .insert(id);
            }
        }
    }

    lights
}

fn build_graph(lights: &LightMap) -> UnGraphMap<u32, ()> {
    let mut graph = UnGraphMap::<u32, ()>::new();
    for (id, connections) in lights.iter() {
        graph.add_node(*id);

        for connection in connections {
            graph.add_edge(*id, *connection, ());
        }
    }

    graph
}

fn get_corners(lights: &LightMap) -> Vec<u32> {
    lights
        .iter()
        .filter(|(_, connections)| connections.len() == 2)
        .map(|(id, _)| *id)
        .collect()
}

fn find_middle(lights: &LightMap) -> u32 {
    let graph = build_graph(&lights);
    let corners = get_corners(lights);

    let distances: Vec<_> = corners
        .iter()
        .map(|corner| dijkstra(&graph, *corner, None, |_| 1u32))
        .collect();

    for id in lights.keys() {
        if corners.contains(&id) {
            continue;
        }

        let mut expected_dist = None;
        let mut is_middle = true;

        for distances_from_corner in &distances {
            let Some(&dist) = distances_from_corner.get(id) else {
                is_middle = false;
                break;
            };

            match expected_dist {
                None => expected_dist = Some(dist),
                Some(expected) if expected == dist => {}
                Some(_) => {
                    is_middle = false;
                    break;
                }
            }
        }

        if is_middle {
            return *id;
        }
    }

    panic!("Couldn't find middle");
}

fn part1(path: &str) {
    let lights = parse_input(path);
    println!("Result: {}", find_middle(&lights));
}

fn get_coordinates(lights: &LightMap, target: u32, known: &[(u32, i32, i32); 3]) -> (i32, i32) {
    let graph = build_graph(lights);
    let corners = get_corners(lights);

    let first_corner = corners[0];
    let dists_to_first = dijkstra(&graph, first_corner, None, |_| 1);

    let (next_corner, side) = corners
        .iter()
        .filter(|&&id| id != first_corner)
        .map(|&id| (id, dists_to_first[&id]))
        .min_by_key(|(_, dist)| *dist)
        .unwrap();

    let dists_to_next = dijkstra(&graph, next_corner, None, |_| 1);
    let mut coords = HashMap::new();
    for id in graph.nodes() {
        let dist_to_first = dists_to_first[&id];
        let dist_to_next = dists_to_next[&id];

        let x = (dist_to_first - dist_to_next + side) / 2;
        let y = dist_to_first - x;

        coords.insert(id, (x, y));
    }

    let transforms = [
        (1, 0, 0, 1),
        (1, 0, 0, -1),
        (-1, 0, 0, 1),
        (-1, 0, 0, -1),
        (0, 1, 1, 0),
        (0, 1, -1, 0),
        (0, -1, 1, 0),
        (0, -1, -1, 0),
    ];

    let &(first_id, first_x, first_y) = &known[0];
    let (local_x, local_y) = coords[&first_id];

    let mut solutions = Vec::new();
    for &(scale_x0, scale_y0, scale_x1, scale_y1) in &transforms {
        let offset_x = first_x - scale_x0 * local_x - scale_y0 * local_y;
        let offset_y = first_y - scale_x1 * local_x - scale_y1 * local_y;

        let valid = known.iter().all(|&(id, x, y)| {
            let (lx, ly) = coords[&id];

            let expected_x = scale_x0 * lx + scale_y0 * ly + offset_x;
            let expected_y = scale_x1 * lx + scale_y1 * ly + offset_y;

            expected_x == x && expected_y == y
        });

        if valid {
            solutions.push((scale_x0, scale_y0, scale_x1, scale_y1, offset_x, offset_y));
        }
    }

    assert_eq!(solutions.len(), 1);

    let (scale_x0, scale_y0, scale_x1, scale_y1, offset_x, offset_y) = solutions[0];
    let (base_x, base_y) = coords[&target];

    let x = scale_x0 * base_x + scale_y0 * base_y + offset_x;
    let y = scale_x1 * base_x + scale_y1 * base_y + offset_y;

    (x, y)
}

fn part2(path: &str, target: u32, known: &[(u32, i32, i32); 3]) {
    let lights = parse_input(path);
    let (x, y) = get_coordinates(&lights, target, &known);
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
        // part2("./ex.txt", 7, &[(1, 11, 20), (2, 10, 22), (3, 12, 20)]);
        part2(
            "./input.txt",
            2026,
            &[(1, 47, 30), (2, 29, 59), (3, 56, 35)],
        );
        println!("Elapsed time: {:.2?}", start.elapsed());
    }
}
