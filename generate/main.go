package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"
)

type Generator struct {
	outputPath string
	keys       []string
	productIDs []int
}

func NewGenerator(outputPath string, numKeys, numIDs int) *Generator {
	return &Generator{
		outputPath: outputPath,
		keys:       make([]string, numKeys),
		productIDs: make([]int, numIDs),
	}
}

func (g *Generator) generateKeys() {
	for i := 0; i < len(g.keys); i++ {
		g.keys[i] = fmt.Sprintf("key-%d", i)
	}
}

func (g *Generator) generateProductIDs() {
	for i := 0; i < len(g.productIDs); i++ {
		g.productIDs[i] = 100 + i
	}
}

func (g *Generator) generateDataFile(name string, numRows int) error {
	filePath := fmt.Sprintf("%s/%s.csv", g.outputPath, name)

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"transaction_id",
		"timestamp",
		"region",
		"product_id",
		"quantity",
		"price",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %v", err)
	}

	rand.Seed(time.Now().UnixNano())

	startTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	endTime := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)
	timeRange := endTime.Sub(startTime).Seconds()

	for i := 1; i <= numRows; i++ {
		transactionID := strconv.Itoa(i)

		randomSeconds := rand.Float64() * timeRange
		timestamp := startTime.Add(time.Duration(randomSeconds) * time.Second).Format("2006-01-02 15:04:05")

		region := g.keys[rand.Intn(len(g.keys))]

		productID := strconv.Itoa(g.productIDs[rand.Intn(len(g.productIDs))])

		quantity := strconv.Itoa(rand.Intn(10) + 1)

		price := fmt.Sprintf("%.2f", rand.Float64()*95+5)

		record := []string{transactionID, timestamp, region, productID, quantity, price}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record at row %d: %v", i, err)
		}

		if i%100000 == 0 {
			fmt.Printf("Generated %d rows...\n", i)
		}
	}

	fmt.Printf("Successfully generated %d rows in %s\n", numRows, filePath)
	return nil
}

func (g *Generator) Generate() error {
	sizes := map[string]int{
		"ten":              10,
		"hundred":          100,
		"thousand":         1000,
		"ten-thousand":     10000,
		"hundred-thousand": 100000,
		"million":          1000000,
		"ten-million":      10000000,
		"hundred-million":  100000000,
		"billion":          1000000000,
	}

	g.generateKeys()
	g.generateProductIDs()

	if _, err := os.Stat(g.outputPath); os.IsNotExist(err) {
		if err := os.Mkdir(g.outputPath, 0o755); err != nil {
			return fmt.Errorf("failed to create output directory: %v", err)
		}
	}

	// spawn goroutines to generate data files
	wg := sync.WaitGroup{}
	errs := make(chan error)

	for name, size := range sizes {
		wg.Add(1)
		go func(name string, size int) {
			if err := g.generateDataFile(name, size); err != nil {
				errs <- fmt.Errorf("failed to generate data for %s - %v", name, err)
			}
			wg.Done()
		}(name, size)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		fmt.Printf("Error: %v\n", err)
	}

	return nil
}

func main() {
	outputPath := flag.String("output", "input", "Directory to create input files")
	numKeys := flag.Int("keys", 10, "Number of keys to generate rows with")
	numRows := flag.Int("rows", 100, "Number of rows to generate")
	flag.Parse()

	g := NewGenerator(*outputPath, *numKeys, *numRows)

	if err := g.Generate(); err != nil {
		fmt.Printf("Error generating data: %v\n", err)
		os.Exit(1)
	}

	return
}
