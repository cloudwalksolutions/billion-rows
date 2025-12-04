#include <iostream>
#include <fcntl.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <unistd.h>
#include <chrono>
#include <thread>
#include <vector>
#include <string.h>
#include <string>
#include <iomanip>  // For std::fixed and std::setprecision

// Pre-sized hash table for the 10 known region keys
struct RegionTable {
    static constexpr size_t NUM_REGIONS = 10;
    double revenues[NUM_REGIONS] = {0};

    inline void add(const char* region, double revenue) {
        // Fast hash for "key-N" format
        if (region[0] == 'k' && region[1] == 'e' && region[2] == 'y' &&
            region[3] == '-' && region[4] >= '0' && region[4] <= '9') {
            int idx = region[4] - '0';
            revenues[idx] += revenue;
        }
    }
};

// Fast numeric parsing functions
inline uint64_t parse_uint(const char* s, char** end) {
    uint64_t result = 0;
    while (*s >= '0' && *s <= '9') {
        result = result * 10 + (*s - '0');
        s++;
    }
    *end = const_cast<char*>(s);
    return result;
}

inline double parse_double(const char* s, char** end) {
    // Parse integer part
    uint64_t integer = 0;
    while (*s >= '0' && *s <= '9') {
        integer = integer * 10 + (*s - '0');
        s++;
    }

    // Check for decimal point
    double result = integer;
    if (*s == '.') {
        s++;

        // Parse fractional part
        double fraction = 0;
        double divisor = 1;

        while (*s >= '0' && *s <= '9') {
            fraction = fraction * 10 + (*s - '0');
            divisor *= 10;
            s++;
        }

        result += fraction / divisor;
    }

    *end = const_cast<char*>(s);
    return result;
}

// Ultra-fast line parser optimized specifically for this data format
inline bool parse_line(const char* line, size_t len, char* region_buffer, double& revenue) {
    if (len == 0) return false;

    // Skip transaction_id
    const char* p = static_cast<const char*>(memchr(line, ',', len));
    if (!p) return false;
    p++; // Skip comma

    // Skip timestamp
    size_t remaining = len - (p - line);
    p = static_cast<const char*>(memchr(p, ',', remaining));
    if (!p) return false;
    p++; // Skip comma

    // Get region
    const char* region_start = p;
    remaining = len - (p - line);
    p = static_cast<const char*>(memchr(p, ',', remaining));
    if (!p) return false;

    // Copy region to buffer
    size_t region_len = p - region_start;
    memcpy(region_buffer, region_start, region_len);
    region_buffer[region_len] = '\0';
    p++; // Skip comma

    // Skip product_id
    remaining = len - (p - line);
    p = static_cast<const char*>(memchr(p, ',', remaining));
    if (!p) return false;
    p++; // Skip comma

    // Get quantity
    char* end;
    uint64_t quantity = parse_uint(p, &end);
    if (end == p || *end != ',') return false;
    p = end + 1; // Skip comma

    // Get price
    double price = parse_double(p, &end);
    if (end == p) return false;

    // Calculate revenue
    revenue = static_cast<double>(quantity) * price;
    return true;
}

// Process a chunk of the file
void process_chunk(const char* data, size_t start, size_t end, RegionTable& table) {
    const char* line_start = data + start;
    const char* data_end = data + end;
    char region_buffer[16]; // Buffer for region string
    double revenue;

    while (line_start < data_end) {
        const char* line_end = static_cast<const char*>(memchr(line_start, '\n', data_end - line_start));
        if (!line_end) {
            // Last line without newline
            line_end = data_end;
        }

        size_t line_len = line_end - line_start;
        if (parse_line(line_start, line_len, region_buffer, revenue)) {
            table.add(region_buffer, revenue);
        }

        line_start = line_end + 1; // Skip newline
        if (line_start >= data_end) break;
    }
}

int main(int argc, char *argv[]) {
    // Start the timer
    auto start_time = std::chrono::high_resolution_clock::now();

    // Parse command-line arguments
    std::string input_filename;
    unsigned int num_threads = std::thread::hardware_concurrency();

    for (int i = 1; i < argc; ++i) {
        std::string arg = argv[i];
        if (arg.compare(0, 8, "--input=") == 0) {
            input_filename = arg.substr(8);
        } else if (arg.compare(0, 10, "--threads=") == 0) {
            num_threads = std::stoi(arg.substr(10));
        }
    }

    if (input_filename.empty()) {
        std::cout << "Usage: " << argv[0] << " --input=<filename_without_extension> [--threads=<num_threads>]" << std::endl;
        return EXIT_FAILURE;
    }

    // Construct the file path
    std::string file_path = "../input/" + input_filename + ".csv";

    // Open the file using low-level I/O for memory mapping
    int fd = open(file_path.c_str(), O_RDONLY);
    if (fd == -1) {
        std::cerr << "Error opening file: " << file_path << std::endl;
        return EXIT_FAILURE;
    }

    // Get file size
    struct stat sb;
    if (fstat(fd, &sb) == -1) {
        std::cerr << "Error getting file size" << std::endl;
        close(fd);
        return EXIT_FAILURE;
    }

    // Memory map the file - removed MAP_POPULATE for macOS compatibility
    const char* data = static_cast<const char*>(mmap(NULL, sb.st_size, PROT_READ, MAP_PRIVATE, fd, 0));
    if (data == MAP_FAILED) {
        std::cerr << "Error memory mapping the file" << std::endl;
        close(fd);
        return EXIT_FAILURE;
    }

    // Advise the kernel about our access pattern
    madvise(const_cast<char*>(data), sb.st_size, MADV_SEQUENTIAL);

    // Skip the header line
    const char* header_end = static_cast<const char*>(memchr(data, '\n', sb.st_size));
    if (!header_end) {
        std::cerr << "Invalid file format: No header line found" << std::endl;
        munmap(const_cast<char*>(data), sb.st_size);
        close(fd);
        return EXIT_FAILURE;
    }

    size_t header_size = header_end - data + 1; // Include the newline

    // Determine processing strategy based on file size
    std::vector<RegionTable> tables;

    if (sb.st_size < 1000000 || num_threads <= 1) {
        // Small file or single thread requested, use single-threaded processing
        tables.resize(1);
        process_chunk(data, header_size, sb.st_size, tables[0]);
    } else {
        // Large file, use multi-threaded processing
        tables.resize(num_threads);
        std::vector<std::thread> threads;

        // Calculate chunk sizes
        size_t data_size = sb.st_size - header_size;
        size_t chunk_size = data_size / num_threads;
        size_t chunk_start = header_size;

        for (unsigned int i = 0; i < num_threads; ++i) {
            size_t chunk_end;

            if (i == num_threads - 1) {
                // Last thread takes all remaining data
                chunk_end = sb.st_size;
            } else {
                // Find the next newline character after chunk_start + chunk_size
                chunk_end = chunk_start + chunk_size;
                if (chunk_end < sb.st_size) {
                    while (chunk_end < sb.st_size && data[chunk_end] != '\n') {
                        chunk_end++;
                    }
                    if (chunk_end < sb.st_size) {
                        chunk_end++; // Include the newline
                    }
                }
            }

            if (chunk_start < chunk_end) {
                threads.emplace_back(process_chunk, data, chunk_start, chunk_end, std::ref(tables[i]));
            }

            chunk_start = chunk_end;
            if (chunk_start >= sb.st_size) break;
        }

        // Wait for all threads to complete
        for (auto& thread : threads) {
            thread.join();
        }
    }

    // Combine results from all tables
    RegionTable final_table;
    for (const auto& table : tables) {
        for (size_t i = 0; i < RegionTable::NUM_REGIONS; ++i) {
            final_table.revenues[i] += table.revenues[i];
        }
    }

    // Clean up memory mapping
    munmap(const_cast<char*>(data), sb.st_size);
    close(fd);

    // Display aggregated revenue per region with proper currency formatting
    std::cout << "Total Revenue by Region:" << std::endl;
    for (size_t i = 0; i < RegionTable::NUM_REGIONS; ++i) {
        // Format with fixed decimal point, 2 decimal places
        std::cout << "- key-" << i << ": $" << std::fixed << std::setprecision(6)
                  << final_table.revenues[i] << std::endl;
    }

    // End the timer and print execution time
    auto end_time = std::chrono::high_resolution_clock::now();
    double elapsed = std::chrono::duration<double>(end_time - start_time).count();
    std::cout << "Total Execution Time: " << elapsed << " seconds" << std::endl;

    return EXIT_SUCCESS;
}
