const fs = require('fs');
const path = require('path');
const csv = require('csv-parser');

// Function to print usage instructions
function printUsage(programName) {
    console.log(`Usage: node ${programName} --input=<filename_without_extension>`);
    console.log(`Example: node ${programName} --input=sales_data`);
}

// Function to parse command-line arguments
function parseArguments() {
    const args = process.argv.slice(2);
    const inputArg = args.find(arg => arg.startsWith('--input='));
    if (!inputArg) {
        return null;
    }
    return inputArg.split('=')[1];
}

function main() {
    const programName = path.basename(process.argv[1]);

    // Start the timer
    const startTime = process.hrtime();

    // Parse command-line arguments
    const inputFilename = parseArguments();
    if (!inputFilename) {
        printUsage(programName);
        process.exit(1);
    }

    // Construct the file path
    const filePath = path.join('..', 'input', `${inputFilename}.csv`);

    // Check if the file exists
    if (!fs.existsSync(filePath)) {
        console.error(`Error: File '${filePath}' does not exist.`);
        process.exit(1);
    }

    // Initialize a Map to store total revenue per region
    const revenueMap = new Map();

    // Create a read stream and parse the CSV
    fs.createReadStream(filePath)
        .pipe(csv())
        .on('data', (row) => {
            try {
                // Extract relevant fields
                const region = row['region'].trim();
                const quantityStr = row['quantity'].trim();
                const priceStr = row['price'].trim();

                // Parse quantity and price
                const quantity = parseInt(quantityStr, 10);
                const price = parseFloat(priceStr);

                if (isNaN(quantity) || isNaN(price)) {
                    console.error(`Invalid data. Skipping row: ${JSON.stringify(row)}`);
                    return;
                }

                // Calculate revenue
                const revenue = quantity * price;

                // Aggregate revenue by region
                if (revenueMap.has(region)) {
                    revenueMap.set(region, revenueMap.get(region) + revenue);
                } else {
                    revenueMap.set(region, revenue);
                }
            } catch (err) {
                console.error(`Error processing row: ${err}`);
            }
        })
        .on('end', () => {
            // Display the aggregated revenue by region
            console.log('Total Revenue by Region:');
            for (const [region, revenue] of revenueMap.entries()) {
                console.log(`- ${region}: $${revenue.toFixed(2)}`);
            }

            // End the timer and display execution time
            const endTime = process.hrtime(startTime);
            const elapsedSeconds = endTime[0] + endTime[1] / 1e9;
            console.log(`Total Execution Time: ${elapsedSeconds.toFixed(6)} seconds`);
        })
        .on('error', (err) => {
            console.error(`Error reading the CSV file: ${err}`);
            process.exit(1);
        });
}

main();
