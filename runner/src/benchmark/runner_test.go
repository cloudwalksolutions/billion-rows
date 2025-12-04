package benchmark

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/pkg/config"
	"billion-rows-runner/src/deviation"
	"billion-rows-runner/src/models"
)

type mockImplementationService struct {
	implementations []models.Implementation
	err             error
}

func (m *mockImplementationService) Discover() ([]models.Implementation, error) {
	return m.implementations, m.err
}

type mockExecutionService struct {
	results map[string]models.Implementation
}

func (m *mockExecutionService) Run(impl models.Implementation, input string) models.Implementation {
	if result, exists := m.results[impl.Name+"-"+input]; exists {
		return result
	}
	impl.Success = true
	impl.ExecutionTime = 1.0
	return impl
}

type mockDeviationService struct {
	alert *models.DeviationAlert
}

func (m *mockDeviationService) AnalyzeDeviations(implementations []models.Implementation) *models.DeviationAlert {
	return m.alert
}

type mockHistoryService struct {
	historical *models.HistoricalResults
	saved      bool
}

func (m *mockHistoryService) Load() *models.HistoricalResults {
	return m.historical
}

func (m *mockHistoryService) Save(historical *models.HistoricalResults) {
	m.saved = true
}

func (m *mockHistoryService) Update(historical *models.HistoricalResults, result models.BenchmarkResult) {
	// Update logic would go here
}

func (m *mockHistoryService) AnalyzeHistoricalDeviations(historical *models.HistoricalResults, result models.BenchmarkResult) {
	// Analysis logic would go here
}

var _ = Describe("Service", func() {
	var (
		cfg           config.Config
		implSvc       *mockImplementationService
		execSvc       *mockExecutionService
		deviationSvc  *mockDeviationService
		historySvc    *mockHistoryService
		benchmarkSvc  *Service
	)

	BeforeEach(func() {
		cfg = config.Config{
			InputSizes: []string{"thousand", "million"},
		}
		implSvc = &mockImplementationService{
			implementations: []models.Implementation{
				{Name: "Golang", Path: "golang"},
				{Name: "Rust", Path: "rust"},
			},
		}
		execSvc = &mockExecutionService{
			results: make(map[string]models.Implementation),
		}
		deviationSvc = &mockDeviationService{}
		historySvc = &mockHistoryService{
			historical: &models.HistoricalResults{
				Results: make(map[string]map[string][]float64),
			},
		}
		benchmarkSvc = NewService(cfg, implSvc, execSvc, deviationSvc, historySvc)
	})

	Describe("RunAll", func() {
		Context("when running all input sizes", func() {
			It("should run all input sizes successfully", func() {
				allResults, err := benchmarkSvc.RunAll()

				Expect(err).ToNot(HaveOccurred())
				Expect(allResults.Results).To(HaveLen(2))
				Expect(allResults.Results["thousand"]).ToNot(BeZero())
				Expect(allResults.Results["million"]).ToNot(BeZero())
				Expect(historySvc.saved).To(BeTrue())
			})

			It("should handle implementation discovery errors", func() {
				implSvc.err = errors.New("discovery failed")

				allResults, err := benchmarkSvc.RunAll()

				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("failed to discover implementations"))
				Expect(allResults.Results).To(BeEmpty())
			})

			It("should handle no implementations found", func() {
				implSvc.implementations = []models.Implementation{}

				allResults, err := benchmarkSvc.RunAll()

				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("no implementations found"))
				Expect(allResults.Results).To(BeEmpty())
			})
		})
	})

	Describe("RunSingle", func() {
		Context("when running a single input size", func() {
			It("should run successfully and sort implementations", func() {
				// Set up different execution times
				execSvc.results["Golang-thousand"] = models.Implementation{
					Name: "Golang", Success: true, ExecutionTime: 2.0,
				}
				execSvc.results["Rust-thousand"] = models.Implementation{
					Name: "Rust", Success: true, ExecutionTime: 1.0,
				}

				result, err := benchmarkSvc.RunSingle("thousand", implSvc.implementations)

				Expect(err).ToNot(HaveOccurred())
				Expect(result.Input).To(Equal("thousand"))
				Expect(result.Implementations).To(HaveLen(2))
				// Should be sorted by execution time
				Expect(result.Implementations[0].Name).To(Equal("Rust"))
				Expect(result.Implementations[1].Name).To(Equal("Golang"))
			})

			It("should detect deviations", func() {
				deviationSvc.alert = &models.DeviationAlert{
					MaxDeviation: 50.0,
					Warning:      "High deviation detected",
				}

				result, err := benchmarkSvc.RunSingle("thousand", implSvc.implementations)

				Expect(err).ToNot(HaveOccurred())
				Expect(result.DeviationAlert).ToNot(BeNil())
				Expect(result.DeviationAlert.MaxDeviation).To(Equal(50.0))
			})

			It("should prioritize successful runs in sorting", func() {
				execSvc.results["Golang-thousand"] = models.Implementation{
					Name: "Golang", Success: false,
				}
				execSvc.results["Rust-thousand"] = models.Implementation{
					Name: "Rust", Success: true, ExecutionTime: 1.0,
				}

				result, err := benchmarkSvc.RunSingle("thousand", implSvc.implementations)

				Expect(err).ToNot(HaveOccurred())
				Expect(result.Implementations[0].Success).To(BeTrue())
				Expect(result.Implementations[1].Success).To(BeFalse())
			})
		})
	})

	Describe("RunSingleWithHistory", func() {
		Context("when running with historical analysis", func() {
			It("should run benchmark and analyze history", func() {
				result, err := benchmarkSvc.RunSingleWithHistory("thousand")

				Expect(err).ToNot(HaveOccurred())
				Expect(result.Input).To(Equal("thousand"))
				Expect(historySvc.saved).To(BeTrue())
			})

			It("should handle implementation discovery errors", func() {
				implSvc.err = errors.New("discovery failed")

				result, err := benchmarkSvc.RunSingleWithHistory("thousand")

				Expect(err).To(HaveOccurred())
				Expect(result).To(BeZero())
			})
		})
	})

	Describe("sortImplementations", func() {
		It("should sort implementations correctly", func() {
			implementations := []models.Implementation{
				{Name: "B", Success: true, ExecutionTime: 2.0},
				{Name: "A", Success: true, ExecutionTime: 1.0},
				{Name: "C", Success: false},
			}

			benchmarkSvc.sortImplementations(implementations)

			Expect(implementations[0].Name).To(Equal("A"))
			Expect(implementations[1].Name).To(Equal("B"))
			Expect(implementations[2].Name).To(Equal("C"))
		})
	})
})
