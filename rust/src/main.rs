use std::collections::HashMap;
use std::env;
use std::fs::File;
use std::io::{self, BufRead, BufReader, Read};
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Instant;

/// Process sales data from a CSV file and calculate total revenue by region.
pub fn process_sales_data(input_filename: &str, num_threads: usize) -> io::Result<HashMap<String, f64>> {
    // Construct the file path
    let file_path = format!("../input/{}.csv", input_filename);

    // Open the file
    let file = File::open(&file_path)?;
    let metadata = file.metadata()?;
    let file_size = metadata.len();

    // Create a large buffer for reading
    let mut reader = BufReader::with_capacity(8 << 20, file);

    // Skip the header line
    let mut header = String::new();
    reader.read_line(&mut header)?;

    // For small files, process in a single thread
    if file_size < 1_000_000 || num_threads <= 1 {
        return process_file_single_thread(reader);
    }

    // For large files, use multi-threaded processing
    process_file_multi_thread(reader, num_threads)
}

/// Process a file in a single thread
fn process_file_single_thread(reader: BufReader<File>) -> io::Result<HashMap<String, f64>> {
    let mut revenue_map = HashMap::new();

    for line in reader.lines() {
        let line = line?;
        if let Some((region, revenue)) = parse_line(&line) {
            *revenue_map.entry(region).or_insert(0.0) += revenue;
        }
    }

    Ok(revenue_map)
}

/// Process a file using multiple threads
fn process_file_multi_thread(mut reader: BufReader<File>, num_threads: usize) -> io::Result<HashMap<String, f64>> {
    // Read the file into a buffer
    let mut buffer = Vec::new();
    reader.read_to_end(&mut buffer)?;

    // Create shared revenue map
    let revenue_map = Arc::new(Mutex::new(HashMap::<String, f64>::new()));
    let mut handles = Vec::with_capacity(num_threads);

    // Calculate chunk size
    let chunk_size = buffer.len() / num_threads;
    let mut start = 0;

    for _ in 0..num_threads {
        if start >= buffer.len() {
            break;
        }

        // Find the end of the current chunk (at a newline boundary)
        let mut end = (start + chunk_size).min(buffer.len());
        if end < buffer.len() {
            while end < buffer.len() && buffer[end] != b'\n' {
                end += 1;
            }
            if end < buffer.len() {
                end += 1; // Include the newline
            }
        }

        // Process this chunk in a separate thread
        let chunk = buffer[start..end].to_vec();
        let revenue_map = Arc::clone(&revenue_map);

        let handle = thread::spawn(move || {
            let mut local_map = HashMap::new();

            // Convert chunk to string and process each line
            let chunk_str = String::from_utf8_lossy(&chunk);
            for line in chunk_str.lines() {
                if let Some((region, revenue)) = parse_line(line) {
                    *local_map.entry(region).or_insert(0.0) += revenue;
                }
            }

            // Merge local results into global map
            let mut global_map = revenue_map.lock().unwrap();
            for (region, revenue) in local_map {
                *global_map.entry(region).or_insert(0.0) += revenue;
            }
        });

        handles.push(handle);
        start = end;
    }

    // Wait for all threads to complete
    for handle in handles {
        handle.join().unwrap();
    }

    // Return the populated revenue map
    let result = Arc::try_unwrap(revenue_map)
        .expect("There are still references to the revenue map")
        .into_inner()
        .unwrap();

    Ok(result)
}

/// Parse a line and extract region and revenue information
#[inline]
fn parse_line(line: &str) -> Option<(String, f64)> {
    let mut parts = line.split(',');

    // Skip transaction_id and timestamp
    parts.next()?;
    parts.next()?;

    // Get region
    let region = parts.next()?.to_string();

    // Skip product_id
    parts.next()?;

    // Parse quantity and price
    let quantity: u64 = parts.next()?.parse().ok()?;
    let price: f64 = parts.next()?.parse().ok()?;

    // Calculate revenue
    let revenue = (quantity as f64) * price;

    Some((region, revenue))
}

fn print_usage(program_name: &str) {
    println!("Usage: {} --input=<filename_without_extension> [--threads=<num_threads>]", program_name);
    println!("Example: {} --input=ten-million --threads=8", program_name);
}

fn main() -> io::Result<()> {
    // Start the timer
    let start_time = Instant::now();

    // Parse command-line arguments
    let args: Vec<String> = env::args().collect();
    let program_name = &args[0];

    // Ensure at least one argument is provided
    if args.len() < 2 {
        print_usage(program_name);
        return Ok(());
    }

    // Parse arguments
    let mut input_filename: Option<String> = None;
    let mut num_threads: usize = 4; // Default to 4 threads

    for arg in &args[1..] {
        if arg.starts_with("--input=") {
            input_filename = Some(arg["--input=".len()..].to_string());
        } else if arg.starts_with("--threads=") {
            if let Ok(n) = arg["--threads=".len()..].parse::<usize>() {
                num_threads = n;
            }
        }
    }

    // Check if input filename was provided
    let input_filename = match input_filename {
        Some(name) => name,
        None => {
            print_usage(program_name);
            return Ok(());
        }
    };

    // Process the sales data
    match process_sales_data(&input_filename, num_threads) {
        Ok(revenue_map) => {
            // Display the aggregated revenue by region
            println!("Total Revenue by Region:");
            let mut revenue_vec: Vec<_> = revenue_map.iter().collect();
            revenue_vec.sort_by(|a, b| a.0.cmp(b.0));
            for (region, revenue) in revenue_vec {
                println!("- {}: ${:.2}", region, revenue);
            }

            // End the timer and print execution time
            let elapsed = start_time.elapsed();
            println!("Total Execution Time: {:.6} seconds", elapsed.as_secs_f64());
        },
        Err(e) => {
            eprintln!("Error processing data: {}", e);
            return Err(e);
        }
    }

    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs::File;
    use std::io::{Write, BufWriter};

    #[test]
    fn test_parse_line() {
        // Valid line
        let line = "1,2023-08-10 20:09:17,key-2,8428,6,55.45";
        let result = parse_line(line);
        assert!(result.is_some());
        let (region, revenue) = result.unwrap();
        assert_eq!(region, "key-2");
        assert_eq!(revenue, 6.0 * 55.45);

        // Invalid lines
        let invalid_lines = [
            "",  // Empty line
            "1,2023-08-10", // Too few fields
            "1,2023-08-10 20:09:17,key-2,8428,invalid,55.45", // Invalid quantity
            "1,2023-08-10 20:09:17,key-2,8428,6,invalid", // Invalid price
        ];

        for line in &invalid_lines {
            assert!(parse_line(line).is_none());
        }
    }

    #[test]
    fn test_revenue_calculation() {
        // Create test data
        let test_data = vec![
            "transaction_id,timestamp,region,product_id,quantity,price",
            "1,2023-08-10 20:09:17,key-2,8428,6,55.45",
            "2,2023-11-10 05:12:22,key-3,1712,4,48.78",
            "3,2023-10-16 14:30:56,key-2,7917,10,18.76",
        ];

        // Create temp file
        let temp_dir = std::env::temp_dir();
        let input_dir = temp_dir.join("input");
        std::fs::create_dir_all(&input_dir).unwrap();
        let file_path = input_dir.join("test.csv");

        {
            let file = File::create(&file_path).unwrap();
            let mut writer = BufWriter::new(file);
            for line in test_data {
                writeln!(writer, "{}", line).unwrap();
            }
        }

        // Process the test file
        let original_dir = std::env::current_dir().unwrap();
        std::env::set_current_dir(&temp_dir).unwrap();

        let result = process_sales_data("test", 1).unwrap();

        // Restore directory
        std::env::set_current_dir(original_dir).unwrap();

        // Verify results
        assert_eq!(result.len(), 2);
        assert!((result["key-2"] - (6.0 * 55.45 + 10.0 * 18.76)).abs() < 0.01);
        assert!((result["key-3"] - (4.0 * 48.78)).abs() < 0.01);

        // Clean up
        std::fs::remove_file(file_path).unwrap_or(());
    }
}
