# Compiler and flags
CXX = g++
CXXFLAGS = -O3 -Wall -std=c++17

# Executable name
TARGET = process

# Source files
SRCS = process.cpp
OBJS = $(SRCS:.cpp=.o)

INPUT ?= million

all: clean build run

build: $(TARGET)

run: build
	@./$(TARGET) --input=$(INPUT)

# Compile object files
$(TARGET): $(OBJS)
	$(CXX) $(CXXFLAGS) -o $(TARGET) $(OBJS)

# Compile each source file into an object file
%.o: %.cpp
	$(CXX) $(CXXFLAGS) -c $< -o $@

# Clean up compiled files
clean:
	@rm -f $(TARGET) $(OBJS)
