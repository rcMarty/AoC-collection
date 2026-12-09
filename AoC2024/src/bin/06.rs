use adv_code_2024::*;
use anyhow::*;
use code_timing_macros::time_snippet;
use const_format::concatcp;
use std::collections::HashSet;
use std::fs::File;
use std::io::{BufRead, BufReader, Write};

const DAY: &str = "06";
const INPUT_FILE: &str = concatcp!("input/", DAY, ".txt");

const TEST: &str = "\
....#.....
.........#
..........
..#.......
.......#..
..........
.#..^.....
........#.
#.........
......#...
";

const TEST2: &str = "\
....#.....
.........#
..........
..#......^
.......#..
..........
.#........
........#.
#.........
......#...
";

fn main() -> Result<()> {
    start_day(DAY);

    //region Part 1
    println!("=== Part 1 ===");

    fn load_map<R: BufRead>(reader: R) -> Result<Vec<Vec<char>>> {
        let mut map = Vec::new();
        for line in reader.lines() {
            let line = line?;
            map.push(line.chars().collect());
        }
        Ok(map)
    }

    enum CheckResult {
        EndOfMap,
        Continue,
        Barrier,
    }
    fn check_path(map: &Vec<Vec<char>>, pos: (usize, usize), dir: char) -> CheckResult {
        let borders = (map[0].len(), map.len());
        let (x, y) = pos;
        match dir {
            '^' => {
                if y == 0 {
                    return CheckResult::EndOfMap;
                }
                match map[y - 1][x] {
                    '#' => CheckResult::Barrier,
                    _ => CheckResult::Continue
                }
            }
            'v' => {
                if y == borders.1 - 1 {
                    return CheckResult::EndOfMap;
                }
                match map[y + 1][x] {
                    '#' => CheckResult::Barrier,
                    _ => CheckResult::Continue
                }
            }
            '<' => {
                if x == 0 {
                    return CheckResult::EndOfMap;
                }
                match map[y][x - 1] {
                    '#' => CheckResult::Barrier,
                    _ => CheckResult::Continue
                }
            }
            '>' => {
                if x == borders.0 - 1 {
                    return CheckResult::EndOfMap;
                }
                match map[y][x + 1] {
                    '#' => CheckResult::Barrier,
                    _ => CheckResult::Continue
                }
            }
            _ => { panic!("Unknown arrow direction: {}", dir) }
        }
    }

    fn part1<R: BufRead>(reader: R) -> Result<usize> {
        let map = load_map(reader)?;

        let mut path_map = map.clone();
        let mut visited_coords = HashSet::<(usize, usize)>::new();
        let mut arrow = '^';
        let mut arr_pos = map.iter().enumerate().find_map(|(y, row)| row.iter().position(|&c| c == arrow).map(|x| (x, y))).unwrap();
        let borders = (map[0].len(), map.len());
        let mut cont = true;
        while cont {
            let _ = visited_coords.insert(arr_pos);
            match arrow {
                '^' => {
                    match check_path(&map, arr_pos, arrow) {
                        CheckResult::EndOfMap => { cont = false; }
                        CheckResult::Continue => {
                            arr_pos.1 -= 1;
                            path_map[arr_pos.1][arr_pos.0] = 'X';
                        }
                        CheckResult::Barrier => { arrow = '>'; }
                    }
                }
                'v' => {
                    match check_path(&map, arr_pos, arrow) {
                        CheckResult::EndOfMap => { cont = false; }
                        CheckResult::Continue => {
                            arr_pos.1 += 1;
                            path_map[arr_pos.1][arr_pos.0] = 'X';
                        }
                        CheckResult::Barrier => { arrow = '<'; }
                    }
                }
                '<' => {
                    match check_path(&map, arr_pos, arrow) {
                        CheckResult::EndOfMap => { cont = false; }
                        CheckResult::Continue => {
                            arr_pos.0 -= 1;
                            path_map[arr_pos.1][arr_pos.0] = 'X';
                        }
                        CheckResult::Barrier => { arrow = '^'; }
                    }
                }
                '>' => {
                    match check_path(&map, arr_pos, arrow) {
                        CheckResult::EndOfMap => { cont = false; }
                        CheckResult::Continue => {
                            arr_pos.0 += 1;
                            path_map[arr_pos.1][arr_pos.0] = 'X';
                        }
                        CheckResult::Barrier => { arrow = 'v'; }
                    }
                }
                _ => { panic!("Unknown arrow direction: {}", arrow) }
            }


            // we are at the end of the map, hurray!
            if arr_pos.0 == 0 || arr_pos.0 == borders.0 || arr_pos.1 == 0 || arr_pos.1 == borders.1 {
                cont = false;
            }
        }

        //save path_map to file
        // let mut path_file = File::create("path_map.txt")?;
        // for row in &path_map {
        //     path_file.write_all(row.iter().collect::<String>().as_bytes())?;
        //     path_file.write_all(b"\n")?;
        // }

        Ok(visited_coords.len())
    }

    assert_eq!(41, part1(BufReader::new(TEST.as_bytes()))?);
    assert_eq!(2, part1(BufReader::new(TEST2.as_bytes()))?);
    // assert_eq!(5242, part1(BufReader::new(File::open(INPUT_FILE)?))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part1(input_file)?);
    println!("Result = {}", result);
    //endregion

    //region Part 2
    println!("\n=== Part 2 ===");

    fn part2<R: BufRead>(reader: R) -> Result<usize> {
        Ok(0)
    }

    assert_eq!(0, part2(BufReader::new(TEST.as_bytes()))?);

    let input_file = BufReader::new(File::open(INPUT_FILE)?);
    let result = time_snippet!(part2(input_file)?);
    println!("Result = {}", result);
    //endregion

    Ok(())
}
