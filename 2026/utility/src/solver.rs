use std::collections::{HashMap, HashSet};
use std::fmt::Write;

type Solution<const OUT_SZ: usize> = [f64; OUT_SZ];

#[derive(Clone)]
pub struct Row<const OUT_SZ: usize> {
    pub equation: HashMap<String, f64>,
    pub result: Solution<OUT_SZ>,
}

type Matrix = Vec<Vec<f64>>;
type System<const OUT_SZ: usize> = [Row<OUT_SZ>];

pub fn to_string<const OUT_SZ: usize>(system: &System<OUT_SZ>) -> String {
    let ids: Vec<_> = get_ids(system);

    let mut str = String::new();
    write!(str, "{}; Pos", ids.join("; ")).unwrap();
    for row in system.iter() {
        write!(
            str,
            "\n{}; ({})",
            ids.iter()
                .map(|id| row.equation.get(id).unwrap_or(&0f64).to_string())
                .collect::<Vec<_>>()
                .join("; "),
            row.result.map(|result| result.to_string()).join(", ")
        )
        .unwrap();
    }

    str
}

fn get_ids<const OUT_SZ: usize>(system: &System<OUT_SZ>) -> Vec<String> {
    let mut seen = HashSet::new();
    system
        .iter()
        .flat_map(|row| row.equation.keys())
        .filter(|id| seen.insert((*id).clone()))
        .cloned()
        .collect()
}

fn build_matrix<const OUT_SZ: usize>(system: &System<OUT_SZ>, ids: &[String]) -> Matrix {
    let row_count = system.len();
    let col_count = ids.len();

    let id_to_idx: HashMap<&str, usize> = ids
        .iter()
        .enumerate()
        .map(|(i, id)| (id.as_str(), i))
        .collect();

    let mut matrix = vec![vec![0f64; col_count + OUT_SZ]; row_count];
    for (r, row) in system.iter().enumerate() {
        for (id, val) in &row.equation {
            matrix[r][id_to_idx[id.as_str()]] = *val;
        }

        for i in 0..OUT_SZ {
            matrix[r][col_count + i] = row.result[i];
        }
    }

    matrix
}

fn solve_matrix<const OUT_SZ: usize>(matrix: &mut Matrix) -> Vec<Solution<OUT_SZ>> {
    if matrix.is_empty() {
        return Vec::new();
    }

    let row_count = matrix.len();
    let col_count = matrix[0].len();
    assert!(matrix.iter().all(|row| row.len() == col_count));
    assert!(col_count >= OUT_SZ);

    let coef_count = col_count - OUT_SZ;
    let mut pivot_cols = Vec::with_capacity(coef_count);
    let mut pivot_row = 0;

    for col in 0..coef_count {
        if pivot_row >= row_count {
            break;
        }

        let mut max_row = pivot_row;
        for row in pivot_row + 1..row_count {
            if matrix[row][col].abs() > matrix[max_row][col].abs() {
                max_row = row;
            }
        }

        let pivot = matrix[max_row][col];
        if pivot.abs() < 1e-12 {
            continue;
        }

        matrix.swap(pivot_row, max_row);
        for row in pivot_row + 1..row_count {
            let multiplier = matrix[row][col] / matrix[pivot_row][col];

            matrix[row][col] = 0.0;

            for c in col + 1..col_count {
                matrix[row][c] -= matrix[pivot_row][c] * multiplier;
            }
        }

        pivot_cols.push(col);
        pivot_row += 1;
    }

    for row in pivot_row..row_count {
        let zero_coefficients = matrix[row][..coef_count]
            .iter()
            .all(|val| val.abs() < 1e-12);
        let zero_results = matrix[row][coef_count..]
            .iter()
            .all(|val| val.abs() < 1e-12);

        if zero_coefficients && !zero_results {
            panic!("Inconsistent system");
        }
    }

    let mut solutions = vec![[0f64; OUT_SZ]; coef_count];
    for row in (0..pivot_cols.len()).rev() {
        let col = pivot_cols[row];
        let pivot = matrix[row][col];

        for i in 0..OUT_SZ {
            let mut result = matrix[row][coef_count + i];
            for c in col + 1..coef_count {
                result -= matrix[row][c] * solutions[c][i];
            }

            result /= pivot;
            solutions[col][i] = result;
        }
    }

    solutions
}

pub fn gaussian_elimination<const OUT_SZ: usize>(
    system: &System<OUT_SZ>,
) -> HashMap<String, Solution<OUT_SZ>> {
    if system.is_empty() {
        return HashMap::new();
    }

    let ids: Vec<String> = get_ids(system);
    let mut matrix = build_matrix(system, &ids);
    let solutions = solve_matrix(&mut matrix);

    ids.into_iter().zip(solutions).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test() {
        // Known system from https://www.storyofmathematics.com/gauss-jordan-elimination/
        let system: Vec<Row<1>> = vec![
            Row {
                equation: HashMap::from([("x".to_string(), 1f64), ("y".to_string(), 2f64)]),
                result: [4f64],
            },
            Row {
                equation: HashMap::from([("y".to_string(), -4f64)]),
                result: [2f64],
            },
        ];

        println!("= START SYSTEM =\n{}", to_string(&system));

        let solved = gaussian_elimination(&system);
        println!(
            "\n= RESULTS =\n{}",
            solved
                .iter()
                .map(|(id, [val])| format!("{id}: {val}"))
                .collect::<Vec<_>>()
                .join(", ")
        );

        let expected = HashMap::from([("x", [5f64]), ("y", [-0.5f64])]);
        println!(
            "\n= EXPECTED RESULTS =\n{}",
            expected
                .iter()
                .map(|(id, [val])| format!("{id}: {val}"))
                .collect::<Vec<_>>()
                .join(", ")
        );

        for (id, val) in solved.iter() {
            assert_eq!(&expected[id.as_str()], val);
        }

        for (id, val) in expected.iter() {
            assert_eq!(&solved[*id], val);
        }
    }
}
