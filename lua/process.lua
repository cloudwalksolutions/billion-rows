
-- Print usage instructions
local function print_usage(prog)
  print(string.format("Usage: lua %s --input=<filename_without_extension>", prog))
  print(string.format("Example: lua %s --input=million", prog))
end

-- Parse command-line arguments (Lua provides the global 'arg' table)
local input_filename = nil
for i = 1, #arg do
  local a = arg[i]
  if a:sub(1, 8) == "--input=" then
    input_filename = a:sub(9)
    break
  end
end

if not input_filename then
  print_usage(arg[0] or "process_sales.lua")
  os.exit(1)
end

-- Construct the file path: "../input/<filename>.csv"
local file_path = "../input/" .. input_filename .. ".csv"

-- Open the CSV file for reading
local file, err = io.open(file_path, "r")
if not file then
  print("Error opening file: " .. file_path)
  os.exit(1)
end

-- Start the timer
local start_time = os.clock()

-- Table to aggregate revenue per region
local revenue = {}

-- Process the CSV file line by line
local line_no = 0
for line in file:lines() do
  line_no = line_no + 1

  -- Skip the header line (assumed to be the first line)
  if line_no == 1 then
    goto continue
  end

  -- Split the line by commas.
  -- This simple split assumes that fields do not contain embedded commas or quotes.
  local fields = {}
  for field in line:gmatch("([^,]+)") do
    table.insert(fields, field)
  end

  -- Ensure there are at least 6 fields
  if #fields < 6 then
    print("Skipping malformed line " .. line_no .. ": " .. line)
    goto continue
  end

  -- Extract and trim relevant fields:
  -- Field indices: region is 3rd, quantity is 5th, price is 6th.
  local region = fields[3]:match("^%s*(.-)%s*$")
  local quantity = tonumber(fields[5])
  local price = tonumber(fields[6])

  if not quantity or not price then
    print("Invalid data on line " .. line_no .. ": " .. line)
    goto continue
  end

  local rev = quantity * price
  revenue[region] = (revenue[region] or 0) + rev

  ::continue::
end

file:close()

-- Display the aggregated revenue by region
print("Total Revenue by Region:")
for region, rev in pairs(revenue) do
  print(string.format("- %s: $%.2f", region, rev))
end

-- End the timer and print the execution time
local elapsed = os.clock() - start_time
print(string.format("Total Execution Time: %.6f seconds", elapsed))
