package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

type Processor struct {
	filepath        string
	lock            sync.Mutex
	revenueByRegion map[string]float64
	recordCh        chan []string
	workerCount     int
}

func NewProcessor(filepath string, workerCount, bufferLen int) *Processor {
	return &Processor{
		filepath:        "../input/" + filepath + ".csv",
		revenueByRegion: make(map[string]float64, 10),

		lock:        sync.Mutex{},
		recordCh:    make(chan []string, bufferLen),
		workerCount: workerCount,
	}
}

func (p *Processor) Process() {
	file, err := os.Open(p.filepath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	csvReader := csv.NewReader(bufio.NewReader(file))

	header, err := csvReader.Read()
	if err != nil {
		fmt.Printf("Error reading header: %v\n", err)
		return
	}

	if len(header) < 6 {
		fmt.Println("Error: CSV file does not have enough columns.")
		return
	}

	startTime := time.Now()

	if p.workerCount > 0 {
		p.startWorkers()
	}

	for {
		record, err := csvReader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}

			fmt.Printf("Error reading record: %v\n", err)
			continue
		}

		if p.workerCount > 0 {
			p.recordCh <- record
		} else {
			if err := p.processRecord(record); err != nil {
				fmt.Println(err)
			}
		}
	}

	close(p.recordCh)

	fmt.Println("Total Revenue by Region:")
	for region, totalRevenue := range p.revenueByRegion {
		fmt.Printf("- %s: $%.2f\n", region, totalRevenue)
	}

	fmt.Printf("Total Execution Time: %.6f seconds", time.Since(startTime).Seconds())
}

func (p *Processor) processRecord(record []string) error {
	region := record[2]

	quantity, err := strconv.Atoi(record[4])
	if err != nil {
		return fmt.Errorf("Invalid quantity '%s' in record: %w\n", record[4], err)
	}

	price, err := strconv.ParseFloat(record[5], 64)
	if err != nil {
		return fmt.Errorf("Invalid price '%s' in record: %w\n", record[5], err)
	}

	revenue := float64(quantity) * price

	if p.workerCount > 0 {
		p.lock.Lock()
		defer p.lock.Unlock()
	}

	p.revenueByRegion[region] += revenue
	return nil
}

func (p *Processor) startWorkers() {
	for i := 0; i < p.workerCount; i++ {
		go p.listenForRecords()
	}
}

func (p *Processor) listenForRecords() {
	for record := range p.recordCh {
		if err := p.processRecord(record); err != nil {
			fmt.Println(err)
		}
	}
}

func main() {
	defaultInputFile := "ten-million"
	inputFile := flag.String("input", defaultInputFile, fmt.Sprintf("Input CSV filename minus extension and path.", defaultInputFile))

	defaultWorkerCount := 0
	workerCount := flag.Int("workers", defaultWorkerCount, fmt.Sprintf("Number of worker threads.", defaultWorkerCount))

	defaultBufferLen := 1000
	bufferLen := flag.Int("buffer", defaultBufferLen, fmt.Sprintf("Buffer length for records.", defaultBufferLen))

	flag.Parse()

	p := NewProcessor(*inputFile, *workerCount, *bufferLen)
	p.Process()
}
