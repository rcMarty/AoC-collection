use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use std::collections::{HashMap, HashSet};
use std::fs::File;
use std::io::{BufRead, BufReader};
use std::mem::swap;
use topological_sort::TopologicalSort;

const DAY: &str = "05";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
47|53
97|13
97|61
97|47
75|29
61|13
75|53
29|13
97|29
53|29
61|53
97|53
61|29
47|13
75|47
97|75
47|61
75|61
47|29
75|13
53|13

75,47,61,53,29
97,61,53,29,13
75,29,13
75,97,47,61,53
61,13,29
97,13,75,29,47
";

fn main() -> Result<()> {
    start_day(DAY);

    //region Part 1
    println!("=== Part 1 ===");


    fn load_rules<R: BufRead>(reader: R) -> Result<(Vec<(usize, usize)>, Vec<Vec<usize>>)> {
        let mut rules = Vec::new();
        let mut data = Vec::new();
        let mut is_rules = true;
        for line in reader.lines() {
            let line = line?;
            if line.is_empty() {
                is_rules = false;
                continue;
            }
            if is_rules {
                if let Some((left, right)) = line.split_once('|') {
                    rules.push((left.parse::<usize>()?, right.parse::<usize>()?));
                }
            } else {
                data.push(line.split(',').map(|s| s.parse::<usize>().unwrap()).collect::<Vec<usize>>());
            }
        }
        Ok((rules, data))
    }

    fn is_correct_order(rules: &[(usize, usize)], line: &[usize]) -> bool {
        let mut order_map = HashMap::new();
        for (i, &number) in line.iter().enumerate() {
            order_map.insert(number, i);
        }
        for &(before, after) in rules {
            if let (Some(&before_idx), Some(&after_idx)) = (order_map.get(&before), order_map.get(&after)) {
                if before_idx > after_idx {
                    return false;
                }
            }
        }
        // println!("correct line: {:?}", line);
        true
    }

    fn part1<R: BufRead>(reader: R) -> Result<usize> {
        let (rules, data) = load_rules(reader)?;
        // println!("{:?}", rules);
        // println!("{:?}", data);
        Ok(data.iter().filter(|line| is_correct_order(&rules, line)).map(|line| line[line.len() / 2]).sum())
    }

    assert_eq!(143, part1(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    // println!("\n=== Part 2 ===");

    fn correct_order<'b>(rules: &[(usize, usize)], line: &'b mut Vec<usize>) -> &'b Vec<usize> {
        let mut topo = TopologicalSort::<usize>::new();
        for (left, right) in rules {
            if line.contains(left) {
                topo.add_dependency(*left, *right);
            }
        }

        let mut vec = Vec::new();
        for number in topo {
            if line.iter().any(|&n| n == number) {
                vec.push(number);
            }
        }

        swap(&mut vec, line);
        line
    }

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        let (rules, mut data) = load_rules(reader)?;
        Ok(data.iter_mut()
            .filter(|line| !is_correct_order(&rules, line))
            .map(|line| correct_order(&rules, line))
            .map(|line| line[line.len() / 2])
            .sum::<usize>())
    }

    assert_eq!(123, part2(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
