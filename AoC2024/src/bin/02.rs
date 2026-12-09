use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use itertools::Itertools;
use std::fs::File;
use std::io::{BufRead, BufReader};

const DAY: &str = "02";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
7 6 4 2 1
1 2 7 8 9
9 7 6 2 1
1 3 2 4 5
8 6 4 4 1
1 3 6 7 9
";

fn main() -> Result<()> {
    start_day(DAY);

    //region Part 1
    println!("=== Part 1 ===");

    fn part1<R: BufRead>(reader: R) -> Result<usize> {
        let mut good = 0;
        for line in reader.lines() {
            let line = line?;
            let numbers: Vec<usize> = line.split_whitespace().map(|s| s.parse().unwrap()).collect();

            let _aa = numbers.iter().tuple_windows().all(|(a, b)| a > b && (a - b) <= 3).then(|| good += 1);
            let _bb = numbers.iter().tuple_windows().all(|(a, b)| a < b && (b - a) <= 3).then(|| good += 1);
        };
        Ok(good)
    }

    assert_eq!(2, part1(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    println!("\n=== Part 2 ===");

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        let mut good = 0;
        for line in reader.lines() {
            let line = line?;
            let numbers: Vec<usize> = line.split_whitespace().map(|s| s.parse().unwrap()).collect();

            let mut is_safe = false;

            if numbers.iter().tuple_windows().all(|(a, b)| a > b && (a - b) <= 3) ||
                numbers.iter().tuple_windows().all(|(a, b)| a < b && (b - a) <= 3) {
                is_safe = true;
            } else {
                // Check if removing one element makes the report safe
                for i in 0..numbers.len() {
                    let mut modified_numbers = numbers.clone();
                    modified_numbers.remove(i);
                    if modified_numbers.iter().tuple_windows().all(|(a, b)| a > b && (a - b) <= 3) ||
                        modified_numbers.iter().tuple_windows().all(|(a, b)| a < b && (b - a) <= 3) {
                        is_safe = true;
                        break;
                    }
                }
            }

            if is_safe {
                good += 1;
            }
        };
        Ok(good)
    }

    assert_eq!(4, part2(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
