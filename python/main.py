import argparse
import csv
import os
import sys
import time

def print_usage(program_name):
    print(f"Usage: {program_name} --input=<filename_without_extension>")
    print(f"Example: {program_name} --input=sales_data")

def parse_arguments():
    parser = argparse.ArgumentParser(description="Process sales data CSV file.")
    parser.add_argument('--input', type=str, required=True, help='Filename without .csv extension')
    args = parser.parse_args()
    return args.input

def main():
    # Start the timer
    start_time = time.time()

    # Parse command-line arguments
    program_name = os.path.basename(sys.argv[0])
    try:
        input_filename = parse_arguments()
    except Exception as e:
        print_usage(program_name)
        sys.exit(1)

    # Construct the file path
    file_path = os.path.join("..", "input", f"{input_filename}.csv")

    # Check if the file exists
    if not os.path.isfile(file_path):
        print(f"Error: File '{file_path}' does not exist.")
        sys.exit(1)

    # Initialize a dictionary to store total revenue per region
    revenue_map = {}

    try:
        with open(file_path, mode='r', newline='', encoding='utf-8') as csvfile:
            csv_reader = csv.reader(csvfile)

            # Read the header line
            header = next(csv_reader, None)
            if header is None:
                print("Error: CSV file is empty.")
                sys.exit(1)

            # Process each subsequent line
            for line_number, row in enumerate(csv_reader, start=2):  # Start at 2 to account for header
                if len(row) < 6:
                    print(f"Skipping malformed line {line_number}: {row}")
                    continue

                try:
                    region = row[2].strip()
                    quantity = int(row[4].strip())
                    price = float(row[5].strip())
                except ValueError as ve:
                    print(f"Invalid data on line {line_number}: {row} ({ve})")
                    continue

                # Calculate revenue
                revenue = quantity * price

                # Aggregate revenue by region
                if region in revenue_map:
                    revenue_map[region] += revenue
                else:
                    revenue_map[region] = revenue

    except Exception as e:
        print(f"Error processing file '{file_path}': {e}")
        sys.exit(1)

    # Display the aggregated revenue by region
    print("Total Revenue by Region:")
    for region, total_revenue in revenue_map.items():
        print(f"- {region}: ${total_revenue:.2f}")

    # End the timer
    end_time = time.time()
    elapsed_time = end_time - start_time
    print(f"Total Execution Time: {elapsed_time:.6f} seconds")

if __name__ == "__main__":
    main()
