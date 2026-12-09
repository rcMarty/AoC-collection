use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use regex::Regex;
use std::fs::File;
use std::io::{BufRead, BufReader};

const DAY: &str = "03";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
xmul(2,4)%&mul[3,7]!@^do_not_mul(5,5)+mul(32,64]then(mul(11,8)mul(8,5))
"; //

const TEST2: &str = "\
xmul(2,4)&mul[3,7]!^don't()_mul(5,5)+mul(32,64)(mul(11,8)undo()?mul(8,5))
"; //

fn main() -> Result<()> {
    start_day(DAY);

    //region Part 1
    println!("=== Part 1 ===");

    fn part1<R: BufRead>(reader: R) -> Result<usize> {
        let re = Regex::new(r"mul\(\d+,\d+\)")?;

        //omg iterators are so sexy
        Ok(reader.lines()
            .map_while(Result::ok)
            .flat_map(|line| re.find_iter(&line).map(|m| String::from(m.as_str())).collect::<Vec<_>>())
            .map(|m| m.as_str().replace("mul(", "").replace(")", ""))
            .filter_map(|str| str.split_once(',').map(|(a, b)| (a.to_string(), b.to_string())))
            .map(|(first, second)| first.parse::<i32>().unwrap() * second.parse::<i32>().unwrap())
            .sum::<i32>() as usize)
    }

    assert_eq!(161, part1(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    println!("\n=== Part 2 ===");

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        let mut sum = 0;

        let line = reader.lines().map(|l| l.unwrap()).collect::<String>();

        let re = Regex::new(r"mul\((\d+),(\d+)\)|do\(\)|don't\(\)")?;
        let strings = re.find_iter(&line).map(|m| m.as_str()).collect::<Vec<&str>>();
        let mut read = true;
        for command in strings {
            match command {
                "do()" => read = true,
                "don't()" => read = false,
                _ => {
                    if read {
                        if let Some((first, second)) = command.replace("mul(", "").replace(")", "").split_once(',') {
                            sum += first.parse::<i32>()? * second.parse::<i32>()?;
                        }
                    }
                }
            }
        }

        Ok(sum as usize)
    }

    assert_eq!(48, part2(BufReader::new(TEST2.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
