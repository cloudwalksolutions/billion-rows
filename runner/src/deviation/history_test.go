package deviation

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
)

var _ = Describe("HistoryService", func() {
	var (
		historySvc *HistoryService
		tempFile   string
	)

	BeforeEach(func() {
		tempDir, err := os.MkdirTemp("", "history_test")
		Expect(err).ToNot(HaveOccurred())
		tempFile = filepath.Join(tempDir, "history.json")
		historySvc = NewHistoryService(tempFile, 25.0)
	})

	AfterEach(func() {
		if tempFile != "" {
			os.RemoveAll(filepath.Dir(tempFile))
		}
	})

	Describe("Load", func() {
		Context("when loading historical results", func() {
			It("should return empty results when file doesn't exist", func() {
				historical := historySvc.Load()

				Expect(historical).ToNot(BeNil())
				Expect(historical.Results).To(BeEmpty())
			})

			It("should return empty results when filename is empty", func() {
				historySvc = NewHistoryService("", 25.0)
				historical := historySvc.Load()

				Expect(historical).ToNot(BeNil())
				Expect(historical.Results).To(BeEmpty())
			})

			It("should load existing historical data", func() {
				// Create test data
				testData := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1, 1.2},
							"Rust":   {0.8, 0.9, 1.0},
						},
					},
				}

				// Save test data
				historySvc.Save(testData)

				// Load and verify
				loaded := historySvc.Load()
				Expect(loaded.Results).To(HaveKey("thousand"))
				Expect(loaded.Results["thousand"]).To(HaveKey("Golang"))
				Expect(loaded.Results["thousand"]["Golang"]).To(Equal([]float64{1.0, 1.1, 1.2}))
			})
		})
	})

	Describe("Save", func() {
		Context("when saving historical results", func() {
			It("should save historical data to file", func() {
				testData := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1},
						},
					},
				}

				historySvc.Save(testData)

				Expect(tempFile).To(BeAnExistingFile())
			})

			It("should not save when filename is empty", func() {
				historySvc = NewHistoryService("", 25.0)
				testData := &models.HistoricalResults{
					Results: make(map[string]map[string][]float64),
				}

				// Should not panic
				historySvc.Save(testData)
			})
		})
	})

	Describe("Update", func() {
		Context("when updating historical results", func() {
			It("should add new results", func() {
				historical := &models.HistoricalResults{
					Results: make(map[string]map[string][]float64),
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 1.0},
						{Name: "Rust", Success: true, ExecutionTime: 0.8},
					},
				}

				historySvc.Update(historical, result)

				Expect(historical.Results).To(HaveKey("thousand"))
				Expect(historical.Results["thousand"]).To(HaveKey("Golang"))
				Expect(historical.Results["thousand"]).To(HaveKey("Rust"))
				Expect(historical.Results["thousand"]["Golang"]).To(ContainElement(1.0))
				Expect(historical.Results["thousand"]["Rust"]).To(ContainElement(0.8))
			})

			It("should append to existing results", func() {
				historical := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1},
						},
					},
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 1.2},
					},
				}

				historySvc.Update(historical, result)

				Expect(historical.Results["thousand"]["Golang"]).To(Equal([]float64{1.0, 1.1, 1.2}))
			})

			It("should limit history to last 10 runs", func() {
				historical := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9},
						},
					},
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 2.0},
					},
				}

				historySvc.Update(historical, result)

				times := historical.Results["thousand"]["Golang"]
				Expect(times).To(HaveLen(10))
				Expect(times[0]).To(Equal(1.1)) // First element should be removed
				Expect(times[9]).To(Equal(2.0)) // New element should be added
			})

			It("should ignore failed implementations", func() {
				historical := &models.HistoricalResults{
					Results: make(map[string]map[string][]float64),
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Failed", Success: false, ExecutionTime: 1.0},
					},
				}

				historySvc.Update(historical, result)

				Expect(historical.Results).To(BeEmpty())
			})
		})
	})

	Describe("AnalyzeHistoricalDeviations", func() {
		Context("when analyzing historical deviations", func() {
			It("should skip analysis when no historical data exists", func() {
				historical := &models.HistoricalResults{
					Results: make(map[string]map[string][]float64),
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 1.0},
					},
				}

				// Should not panic
				historySvc.AnalyzeHistoricalDeviations(historical, result)
			})

			It("should skip analysis with insufficient historical data", func() {
				historical := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1}, // Only 2 data points, need at least 3
						},
					},
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 5.0}, // Significant deviation
					},
				}

				// Should not panic and should not output anything
				historySvc.AnalyzeHistoricalDeviations(historical, result)
			})

			It("should detect significant historical deviations", func() {
				historical := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Golang": {1.0, 1.1, 1.0, 5.0}, // Current run is 5.0, others are ~1.0
						},
					},
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 5.0},
					},
				}

				// Should detect the deviation but we can't easily test console output
				// This test mainly ensures the function doesn't panic
				historySvc.AnalyzeHistoricalDeviations(historical, result)
			})

			It("should skip failed implementations", func() {
				historical := &models.HistoricalResults{
					Results: map[string]map[string][]float64{
						"thousand": {
							"Failed": {1.0, 1.1, 1.2},
						},
					},
				}

				result := models.BenchmarkResult{
					Input: "thousand",
					Implementations: []models.Implementation{
						{Name: "Failed", Success: false, ExecutionTime: 5.0},
					},
				}

				// Should not panic
				historySvc.AnalyzeHistoricalDeviations(historical, result)
			})
		})
	})
})
