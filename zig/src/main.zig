const std = @import("std");
const io = std.io;
const fs = std.fs;
const mem = std.mem;
const Allocator = std.mem.Allocator;
const testing = std.testing;

// Data structures
const Revenue = struct {
    values: [10]f64,

    const Self = @This();

    pub fn init() Self {
        return Self{ .values = [_]f64{0.0} ** 10 };
    }

    pub fn add(self: *Self, region_idx: u8, amount: f64) void {
        if (region_idx < 10) {
            self.values[region_idx] += amount;
        }
    }

    pub fn get(self: *const Self, region_idx: u8) f64 {
        if (region_idx < 10) {
            return self.values[region_idx];
        }
        return 0.0;
    }

    pub fn print(self: *const Self) !void {
        const stdout = io.getStdOut().writer();
        try stdout.print("Total Revenue by Region:\n", .{});
        for (self.values, 0..) |revenue, i| {
            try stdout.print("- key-{d}: ${d:.2}\n", .{ i, revenue });
        }
    }
};

// Core processing functions
pub fn parseRegionIndex(region: []const u8) ?u8 {
    if (region.len == 5 and region[0] == 'k' and region[1] == 'e' and
        region[2] == 'y' and region[3] == '-')
    {
        const idx = region[4] - '0';
        if (idx <= 9) return idx;
    }
    return null;
}

pub fn parseQuantity(str: []const u8) !u64 {
    if (str.len == 0) return error.InvalidNumber;

    var result: u64 = 0;
    for (str) |c| {
        if (c < '0' or c > '9') return error.InvalidNumber;
        // Check for overflow
        if (result > (std.math.maxInt(u64) - @as(u64, c - '0')) / 10) {
            return error.Overflow;
        }
        result = result * 10 + @as(u64, c - '0');
    }
    return result;
}

pub fn parsePrice(str: []const u8) !f64 {
    if (str.len == 0) return error.InvalidNumber;

    // Find decimal point
    var decimal_pos: ?usize = null;
    for (str, 0..) |c, i| {
        if (c == '.') {
            decimal_pos = i;
            break;
        }
    }

    // Parse integer part
    const int_part = if (decimal_pos) |pos|
        parseQuantity(str[0..pos]) catch return error.InvalidNumber
    else
        parseQuantity(str) catch return error.InvalidNumber;

    // Parse decimal part if present
    var decimal_part: u64 = 0;
    var decimal_places: u32 = 0;

    if (decimal_pos) |pos| {
        const decimal_str = str[pos + 1 ..];
        for (decimal_str) |c| {
            if (c < '0' or c > '9') return error.InvalidNumber;
            // Protect against overflow
            if (decimal_part > (std.math.maxInt(u64) - @as(u64, c - '0')) / 10) {
                break; // Truncate if too many decimal places
            }
            decimal_part = decimal_part * 10 + @as(u64, c - '0');
            decimal_places += 1;
        }
    }

    // Combine integer and decimal parts
    var result = @as(f64, @floatFromInt(int_part));
    if (decimal_places > 0) {
        const divisor = std.math.pow(f64, 10.0, @as(f64, @floatFromInt(decimal_places)));
        result += @as(f64, @floatFromInt(decimal_part)) / divisor;
    }

    return result;
}

pub fn parseLine(line: []const u8) ?struct { region_idx: u8, revenue: f64 } {
    if (line.len == 0) return null;

    // Find comma positions
    var comma_positions: [6]usize = undefined;
    var comma_count: usize = 0;

    for (line, 0..) |c, i| {
        if (c == ',') {
            if (comma_count < comma_positions.len) {
                comma_positions[comma_count] = i;
                comma_count += 1;
            }
        }
    }

    if (comma_count < 5) return null;

    // Extract fields: ID,Product,Region,Date,Quantity,Price
    const region = line[comma_positions[1] + 1 .. comma_positions[2]];
    const quantity_str = line[comma_positions[3] + 1 .. comma_positions[4]];
    const price_start = comma_positions[4] + 1;
    const price_end = if (comma_count > 5) comma_positions[5] else line.len;
    const price_str = line[price_start..price_end];

    // Parse each component
    const region_idx = parseRegionIndex(region) orelse return null;
    const quantity = parseQuantity(quantity_str) catch return null;
    const price = parsePrice(price_str) catch return null;

    const revenue = @as(f64, @floatFromInt(quantity)) * price;
    return .{ .region_idx = region_idx, .revenue = revenue };
}

pub fn processData(data: []const u8, revenues: *Revenue) void {
    var pos: usize = 0;

    // Skip header
    while (pos < data.len and data[pos] != '\n') pos += 1;
    if (pos < data.len) pos += 1;

    // Process each line
    while (pos < data.len) {
        const line_start = pos;
        while (pos < data.len and data[pos] != '\n') pos += 1;

        if (pos > line_start) {
            const line = data[line_start..pos];
            if (parseLine(line)) |result| {
                revenues.add(result.region_idx, result.revenue);
            }
        }

        if (pos < data.len) pos += 1; // Skip newline
    }
}

pub fn processFile(file_path: []const u8, allocator: Allocator) !Revenue {
    const file = try fs.cwd().openFile(file_path, .{});
    defer file.close();

    const file_size = try file.getEndPos();
    const data = try allocator.alloc(u8, file_size);
    defer allocator.free(data);
    _ = try file.readAll(data);

    var revenues = Revenue.init();
    processData(data, &revenues);
    return revenues;
}

// Application entry point
pub fn runApp(args: []const []const u8, allocator: Allocator) !void {
    if (args.len < 2) {
        const stdout = io.getStdOut().writer();
        try stdout.print("Usage: {s} --input=<filename_without_extension>\n", .{"process"});
        try stdout.print("Example: {s} --input=million\n", .{"process"});
        return;
    }

    var input_value: ?[]const u8 = null;
    for (args[1..]) |arg| {
        if (mem.startsWith(u8, arg, "--input=")) {
            input_value = arg[8..];
            break;
        }
    }

    if (input_value == null) {
        std.debug.print("Missing required flag: --input\n", .{});
        return;
    }

    const file_path = try std.fmt.allocPrint(allocator, "../input/{s}.csv", .{input_value.?});
    defer allocator.free(file_path);

    const start_time = std.time.nanoTimestamp();
    const revenues = try processFile(file_path, allocator);
    const end_time = std.time.nanoTimestamp();

    try revenues.print();

    const elapsed_sec = @as(f64, @floatFromInt(end_time - start_time)) / 1_000_000_000.0;
    const stdout = io.getStdOut().writer();
    try stdout.print("Total Execution Time: {d:.6} seconds\n", .{elapsed_sec});
}

// Minimal main function
pub fn main() !void {
    const allocator = std.heap.page_allocator;
    const args = try std.process.argsAlloc(allocator);
    defer std.process.argsFree(allocator, args);
    try runApp(args, allocator);
}

// ============================================================================
// COMPREHENSIVE TEST SUITE
// ============================================================================

test "Revenue.init" {
    const revenue = Revenue.init();
    for (revenue.values) |value| {
        try testing.expect(value == 0.0);
    }
}

test "Revenue.add and get" {
    var revenue = Revenue.init();

    revenue.add(0, 100.5);
    revenue.add(5, 200.25);
    revenue.add(9, 50.0);
    revenue.add(10, 999.0); // Should be ignored (out of bounds)

    try testing.expectApproxEqRel(100.5, revenue.get(0), 0.001);
    try testing.expectApproxEqRel(200.25, revenue.get(5), 0.001);
    try testing.expectApproxEqRel(50.0, revenue.get(9), 0.001);
    try testing.expect(revenue.get(10) == 0.0); // Out of bounds returns 0

    // Test accumulation
    revenue.add(0, 50.0);
    try testing.expectApproxEqRel(150.5, revenue.get(0), 0.001);
}

test "parseRegionIndex - valid regions" {
    try testing.expect(parseRegionIndex("key-0").? == 0);
    try testing.expect(parseRegionIndex("key-5").? == 5);
    try testing.expect(parseRegionIndex("key-9").? == 9);
}

test "parseRegionIndex - invalid regions" {
    try testing.expect(parseRegionIndex("key-10") == null);
    try testing.expect(parseRegionIndex("key-") == null);
    try testing.expect(parseRegionIndex("key") == null);
    try testing.expect(parseRegionIndex("region-5") == null);
    try testing.expect(parseRegionIndex("") == null);
    try testing.expect(parseRegionIndex("key-a") == null);
}

test "parseQuantity - valid inputs" {
    try testing.expect(try parseQuantity("0") == 0);
    try testing.expect(try parseQuantity("123") == 123);
    try testing.expect(try parseQuantity("1000000") == 1000000);
}

test "parseQuantity - invalid inputs" {
    try testing.expectError(error.InvalidNumber, parseQuantity(""));
    try testing.expectError(error.InvalidNumber, parseQuantity("abc"));
    try testing.expectError(error.InvalidNumber, parseQuantity("12.34"));
    try testing.expectError(error.InvalidNumber, parseQuantity("12a"));
    try testing.expectError(error.InvalidNumber, parseQuantity("-123"));
}

test "parsePrice - integers" {
    try testing.expectApproxEqRel(100.0, try parsePrice("100"), 0.001);
    try testing.expectApproxEqRel(0.0, try parsePrice("0"), 0.001);
    try testing.expectApproxEqRel(999999.0, try parsePrice("999999"), 0.001);
}

test "parsePrice - decimals" {
    try testing.expectApproxEqRel(123.45, try parsePrice("123.45"), 0.001);
    try testing.expectApproxEqRel(0.5, try parsePrice("0.5"), 0.001);
    try testing.expectApproxEqRel(100.0, try parsePrice("100.0"), 0.001);
    try testing.expectApproxEqRel(0.01, try parsePrice("0.01"), 0.001);
}

test "parsePrice - edge cases" {
    try testing.expectApproxEqRel(5.0, try parsePrice("5."), 0.001);
    try testing.expectApproxEqRel(5.123456, try parsePrice("5.123456"), 0.000001);
}

test "parsePrice - invalid inputs" {
    try testing.expectError(error.InvalidNumber, parsePrice(""));
    try testing.expectError(error.InvalidNumber, parsePrice("abc"));
    try testing.expectError(error.InvalidNumber, parsePrice("12.34.56"));
    try testing.expectError(error.InvalidNumber, parsePrice("12.ab"));
}

test "parseLine - valid line" {
    const line = "1,Widget,key-3,2023-01-01,100,50.25";
    const result = parseLine(line).?;

    try testing.expect(result.region_idx == 3);
    try testing.expectApproxEqRel(5025.0, result.revenue, 0.001);
}

test "parseLine - different regions" {
    const test_cases = [_]struct { line: []const u8, expected_idx: u8, expected_revenue: f64 }{
        .{ .line = "1,Product,key-0,2023-01-01,10,100.0", .expected_idx = 0, .expected_revenue = 1000.0 },
        .{ .line = "2,Product,key-9,2023-01-01,5,200.5", .expected_idx = 9, .expected_revenue = 1002.5 },
        .{ .line = "3,Product,key-5,2023-01-01,20,25.25", .expected_idx = 5, .expected_revenue = 505.0 },
    };

    for (test_cases) |case| {
        const result = parseLine(case.line).?;
        try testing.expect(result.region_idx == case.expected_idx);
        try testing.expectApproxEqRel(case.expected_revenue, result.revenue, 0.001);
    }
}

test "parseLine - zero values" {
    const line1 = "1,Widget,key-2,2023-01-01,0,100.0";
    const result1 = parseLine(line1).?;
    try testing.expectApproxEqRel(0.0, result1.revenue, 0.001);

    const line2 = "2,Widget,key-2,2023-01-01,100,0.0";
    const result2 = parseLine(line2).?;
    try testing.expectApproxEqRel(0.0, result2.revenue, 0.001);
}

test "parseLine - invalid lines" {
    try testing.expect(parseLine("") == null);
    try testing.expect(parseLine("1,Widget,key-2") == null); // Too few fields
    try testing.expect(parseLine("1,Widget,invalid-region,2023-01-01,100,50.0") == null);
    try testing.expect(parseLine("1,Widget,key-2,2023-01-01,invalid,50.0") == null);
    try testing.expect(parseLine("1,Widget,key-2,2023-01-01,100,invalid") == null);
}

test "processData - single line" {
    const data = "ID,Product,Region,Date,Quantity,Price\n1,Widget,key-2,2023-01-01,100,50.0\n";
    var revenues = Revenue.init();

    processData(data, &revenues);

    try testing.expectApproxEqRel(5000.0, revenues.get(2), 0.001);
    // All other regions should be 0
    for (0..10) |i| {
        if (i != 2) {
            try testing.expect(revenues.get(@intCast(i)) == 0.0);
        }
    }
}

test "processData - multiple lines same region" {
    const data =
        \\ID,Product,Region,Date,Quantity,Price
        \\1,Widget,key-5,2023-01-01,100,10.0
        \\2,Gadget,key-5,2023-01-02,50,20.0
        \\3,Tool,key-5,2023-01-03,25,30.0
    ;

    var revenues = Revenue.init();
    processData(data, &revenues);

    // key-5: (100*10) + (50*20) + (25*30) = 1000 + 1000 + 750 = 2750
    try testing.expectApproxEqRel(2750.0, revenues.get(5), 0.001);
}

test "processData - multiple regions" {
    const data =
        \\ID,Product,Region,Date,Quantity,Price
        \\1,Widget,key-0,2023-01-01,10,100.0
        \\2,Gadget,key-3,2023-01-02,5,200.0
        \\3,Tool,key-7,2023-01-03,20,50.0
        \\4,Widget,key-0,2023-01-04,15,75.0
    ;

    var revenues = Revenue.init();
    processData(data, &revenues);

    try testing.expectApproxEqRel(2125.0, revenues.get(0), 0.001); // 10*100 + 15*75
    try testing.expectApproxEqRel(1000.0, revenues.get(3), 0.001); // 5*200
    try testing.expectApproxEqRel(1000.0, revenues.get(7), 0.001); // 20*50
}

test "processData - malformed lines mixed with valid" {
    const data =
        \\ID,Product,Region,Date,Quantity,Price
        \\1,Widget,key-1,2023-01-01,100,10.0
        \\2,Gadget,invalid-region,2023-01-02,50,20.0
        \\3,Tool,key-2,2023-01-03,invalid,30.0
        \\4,Widget,key-1,2023-01-04,25,40.0
        \\5,Incomplete
    ;

    var revenues = Revenue.init();
    processData(data, &revenues);

    // Only lines 1 and 4 should be processed
    try testing.expectApproxEqRel(2000.0, revenues.get(1), 0.001); // 100*10 + 25*40
    try testing.expect(revenues.get(2) == 0.0); // Line 3 was invalid
}

test "processData - empty and whitespace handling" {
    const data =
        \\ID,Product,Region,Date,Quantity,Price
        \\
        \\1,Widget,key-4,2023-01-01,50,100.0
        \\
    ;

    var revenues = Revenue.init();
    processData(data, &revenues);

    try testing.expectApproxEqRel(5000.0, revenues.get(4), 0.001);
}

test "processData - header only" {
    const data = "ID,Product,Region,Date,Quantity,Price\n";
    var revenues = Revenue.init();

    processData(data, &revenues);

    // All revenues should be 0
    for (0..10) |i| {
        try testing.expect(revenues.get(@intCast(i)) == 0.0);
    }
}

test "processData - large numbers" {
    const data =
        \\ID,Product,Region,Date,Quantity,Price
        \\1,Widget,key-6,2023-01-01,1000000,1.5
        \\2,Gadget,key-6,2023-01-02,1,999999.99
    ;

    var revenues = Revenue.init();
    processData(data, &revenues);

    const expected = 1500000.0 + 999999.99;
    try testing.expectApproxEqRel(expected, revenues.get(6), 0.001);
}

test "runApp - missing input flag" {
    const allocator = testing.allocator;
    const args = [_][]const u8{"program"};

    // This should not crash, just print usage
    runApp(&args, allocator) catch unreachable;
}

test "runApp - invalid input flag" {
    const allocator = testing.allocator;
    const args = [_][]const u8{ "program", "--invalid-flag" };

    // This should not crash, just print error
    runApp(&args, allocator) catch unreachable;
}

// Integration test with temporary file
test "processFile - integration" {
    const allocator = testing.allocator;

    // Create temporary directory and file
    var tmp_dir = testing.tmpDir(.{});
    defer tmp_dir.cleanup();

    const test_data =
        \\ID,Product,Region,Date,Quantity,Price
        \\1,Widget,key-1,2023-01-01,100,25.5
        \\2,Gadget,key-8,2023-01-02,50,100.0
        \\3,Tool,key-1,2023-01-03,25,40.0
    ;

    // Write test file
    const file = try tmp_dir.dir.createFile("test.csv", .{});
    defer file.close();
    try file.writeAll(test_data);

    // Get the absolute path
    const tmp_path = try tmp_dir.dir.realpathAlloc(allocator, "test.csv");
    defer allocator.free(tmp_path);

    // Process the file
    const revenues = try processFile(tmp_path, allocator);

    // Verify results
    try testing.expectApproxEqRel(3550.0, revenues.get(1), 0.001); // 100*25.5 + 25*40
    try testing.expectApproxEqRel(5000.0, revenues.get(8), 0.001); // 50*100
}

// Performance benchmarks
test "benchmark - parsing performance" {
    const allocator = testing.allocator;

    // Generate test data
    var data_list = std.ArrayList(u8).init(allocator);
    defer data_list.deinit();

    try data_list.appendSlice("ID,Product,Region,Date,Quantity,Price\n");

    // Generate 10,000 lines of test data
    var i: u32 = 1;
    while (i <= 10000) : (i += 1) {
        const region_idx = i % 10;
        const line = try std.fmt.allocPrint(allocator, "{d},Product{d},key-{d},2023-01-01,{d},{d:.2}\n", .{ i, i, region_idx, i % 100 + 1, @as(f64, @floatFromInt(i % 1000)) * 0.1 });
        defer allocator.free(line);
        try data_list.appendSlice(line);
    }

    const data = data_list.items;

    // Benchmark processing
    const start_time = std.time.nanoTimestamp();
    var revenues = Revenue.init();
    processData(data, &revenues);
    const end_time = std.time.nanoTimestamp();

    const elapsed_ms = @as(f64, @floatFromInt(end_time - start_time)) / 1_000_000.0;

    // Verify we processed data correctly
    var total_revenue: f64 = 0;
    for (0..10) |idx| {
        total_revenue += revenues.get(@intCast(idx));
    }
    try testing.expect(total_revenue > 0);

    // Performance assertion - should complete in reasonable time
    try testing.expect(elapsed_ms < 100.0); // Should complete in under 100ms
}
