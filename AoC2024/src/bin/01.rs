use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use std::collections::HashMap;
use std::fs::File;
use std::io::{BufRead, BufReader};

const DAY: &str = "01";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
3   4
4   3
2   5
1   3
3   9
3   3
";

fn main() -> Result<()> {
    start_day(DAY);
    //region Part 1
    println!("=== Part 1 ===");

    fn load_input<R: BufRead>(reader: R) -> Result<Vec<(usize, usize)>> {
        let mut input = Vec::new();
        for line in reader.lines() {
            let line = line?;
            let mut parts = line.split_whitespace();
            let a = parts.next().unwrap().parse::<usize>()?;
            let b = parts.next().unwrap().parse::<usize>()?;
            input.push((a, b));
        }
        Ok(input)
    }

    fn part1<R: BufRead>(reader: R) -> Result<usize> {

        //read input into a vector of tuples
        let input = load_input(reader)?;

        //sort the two vectors
        let mut vec1 = input.iter().map(|(a, _)| a).collect::<Vec<_>>();
        let mut vec2 = input.iter().map(|(_, b)| b).collect::<Vec<_>>();
        vec1.sort();
        vec2.sort();


        Ok(vec1.iter().zip(vec2).map(|(&&fi, &sec)| {
            if fi > sec {
                fi - sec
            } else {
                sec - fi
            }
        }).sum())
    }

    assert_eq!(11, part1(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    println!("\n=== Part 2 ===");

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        let input = load_input(reader)?;
        let vec1 = input.iter().map(|(a, _)| a).collect::<Vec<_>>();
        let vec2 = input.iter().map(|(_, b)| b).collect::<Vec<_>>();

        Ok(vec1.iter().map(|&&left| left * vec2.iter().filter(|&&&right| right == left).count()).sum())
    }

    assert_eq!(31, part2(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
