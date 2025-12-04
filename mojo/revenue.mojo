from python import dict, open, print, time
from python.builtins import float, int, str

fn main():
    let start_time = time.time()

    # Change path to your real CSV file
    let file_path = "../input/billion.csv"
    let file = open(file_path, "r")

    # Initialize revenue aggregation map
    let revenue_map = dict[str, float]()

    var line_number = 0
    for line in file:
        line_number += 1
        if line_number == 1:
            continue  # skip header

        let fields = line.strip().split(",")
        if len(fields) < 4:
            print("Skipping malformed line", line_number)
            continue

        let region = fields[0]
        let quantity_str = fields[2]
        let price_str = fields[3]

        try:
            let quantity = int(quantity_str)
            let price = float(price_str)
            let revenue = quantity * price

            if region in revenue_map:
                revenue_map[region] += revenue
            else:
                revenue_map[region] = revenue
        except:
            print("Failed parsing line", line_number)
            continue

    print("Total Revenue by Region:")
    for (region, revenue) in revenue_map.items():
        print(f"{region}: ${revenue:.2f}")

    let elapsed = time.time() - start_time
    print(f"Total Execution Time: {elapsed:.4f} seconds")
