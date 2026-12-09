use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use std::fs::File;
use std::io::{BufRead, BufReader};

const DAY: &str = "04";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
MMMSXXMASM
MSAMXMSMSA
AMXSXMAAMM
MSAMASMSMX
XMASAMXAMM
XXAMMXXAMA
SMSMSASXSS
SAXAMASAAA
MAMMMXMMMM
MXMXAXMASX
";

fn main() -> Result<()> {
    start_day(DAY);

    //region Part 1
    println!("=== Part 1 ===");

    fn check_rows(cross: Vec<String>, words: Vec<String>) -> usize {
        let mut appear = 0;
        let rows = cross.len();
        let cols = cross[0].len();

        // Check rows
        for i in 0..rows {
            for word in &words {
                for j in 0..cols {
                    if j + word.len() <= cols && &cross[i][j..j + word.len()] == word {
                        appear += 1;
                    }
                }
            }
        }

        appear
    }

    fn part1<R: BufRead>(reader: R) -> Result<usize> {
        let mut appear = 0;
        let cross = reader.lines().map_while(Result::ok).collect::<Vec<String>>();
        let words = vec!["XMAS".to_string(), "SAMX".to_string()];

        let rows = cross.len();
        let cols = cross[0].len();

        // Check rows
        appear += check_rows(cross.clone(), words.clone());
        // Check columns
        let rotated = (0..cols).map(|j| (0..rows).map(|i| cross[i].chars().nth(j).unwrap()).collect::<String>()).collect();
        appear += check_rows(rotated, words.clone());


        // Check main diagonals
        for i in 0..rows {
            for j in 0..cols {
                for word in &words {
                    if i + word.len() <= rows && j + word.len() <= cols && (0..word.len()).all(|k| cross[i + k].chars().nth(j + k).unwrap() == word.chars().nth(k).unwrap()) {
                        appear += 1;
                    }
                }
            }
        }

        // Check anti-diagonals
        for i in 0..rows {
            for j in 0..cols {
                for word in &words {
                    if i + word.len() <= rows && j >= word.len() - 1 && (0..word.len()).all(|k| cross[i + k].chars().nth(j - k).unwrap() == word.chars().nth(k).unwrap()) {
                        appear += 1;
                    }
                }
            }
        }

        Ok(appear)
    }

    assert_eq!(18, part1(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    println!("\n=== Part 2 ===");

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        let mut appear = 0;
        let cross = reader.lines().map_while(Result::ok).map(|line| line.chars().collect()).collect::<Vec<Vec<char>>>();
        let n = cross.len();
        let m = cross[0].len();

        // find A and check if it's a cross
        for i in 1..n - 1 {
            for j in 1..m - 1 {
                if cross[i][j] == 'A' {
                    let mut good = 1;
                    // top
                    if !((cross[i - 1][j - 1] == 'M' && cross[i + 1][j + 1] == 'S') || (cross[i - 1][j - 1] == 'S' && cross[i + 1][j + 1] == 'M')) {
                        good = 0;
                    }
                    // bottom
                    if !((cross[i - 1][j + 1] == 'M' && cross[i + 1][j - 1] == 'S') || (cross[i - 1][j + 1] == 'S' && cross[i + 1][j - 1] == 'M')) {
                        good = 0;
                    }
                    appear += good;
                }
            }
        }

        Ok(appear)
    }

    assert_eq!(9, part2(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
