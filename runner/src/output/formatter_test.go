package output

import (
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
)

var _ = Describe("Service", func() {
	var (
		outputSvc *Service
		tempDir   string
	)

	BeforeEach(func() {
		outputSvc = NewService()
		var err error
		tempDir, err = os.MkdirTemp("", "output_test")
		Expect(err).ToNot(HaveOccurred())
	})

	AfterEach(func() {
		if tempDir != "" {
			os.RemoveAll(tempDir)
		}
	})

	Describe("SaveResult", func() {
		Context("when saving a single result", func() {
			It("should save result to JSON file", func() {
				result := models.BenchmarkResult{
					Timestamp: time.Now(),
					Input:     "thousand",
					Implementations: []models.Implementation{
						{Name: "Golang", Success: true, ExecutionTime: 1.0},
					},
				}

				filename := filepath.Join(tempDir, "result.json")
				err := outputSvc.SaveResult(result, filename)

				Expect(err).ToNot(HaveOccurred())
				Expect(filename).To(BeAnExistingFile())

				// Verify file content
				data, err := os.ReadFile(filename)
				Expect(err).ToNot(HaveOccurred())
				Expect(string(data)).To(ContainSubstring("thousand"))
				Expect(string(data)).To(ContainSubstring("Golang"))
			})

			It("should return nil when filename is empty", func() {
				result := models.BenchmarkResult{}
				err := outputSvc.SaveResult(result, "")

				Expect(err).ToNot(HaveOccurred())
			})

			It("should return error when file creation fails", func() {
				result := models.BenchmarkResult{}
				invalidPath := "/invalid/path/file.json"
				err := outputSvc.SaveResult(result, invalidPath)

				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("failed to create output file"))
			})
		})
	})

	Describe("SaveAllResults", func() {
		Context("when saving all results", func() {
			It("should save all results to JSON file", func() {
				allResults := models.AllResults{
					Timestamp: time.Now(),
					Results: map[string]models.BenchmarkResult{
						"thousand": {
							Input: "thousand",
							Implementations: []models.Implementation{
								{Name: "Golang", Success: true, ExecutionTime: 1.0},
							},
						},
						"million": {
							Input: "million",
							Implementations: []models.Implementation{
								{Name: "Rust", Success: true, ExecutionTime: 2.0},
							},
						},
					},
				}

				filename := filepath.Join(tempDir, "all_results.json")
				err := outputSvc.SaveAllResults(allResults, filename)

				Expect(err).ToNot(HaveOccurred())
				Expect(filename).To(BeAnExistingFile())

				// Verify file content
				data, err := os.ReadFile(filename)
				Expect(err).ToNot(HaveOccurred())
				Expect(string(data)).To(ContainSubstring("thousand"))
				Expect(string(data)).To(ContainSubstring("million"))
				Expect(string(data)).To(ContainSubstring("Golang"))
				Expect(string(data)).To(ContainSubstring("Rust"))
			})

			It("should return nil when filename is empty", func() {
				allResults := models.AllResults{}
				err := outputSvc.SaveAllResults(allResults, "")

				Expect(err).ToNot(HaveOccurred())
			})

			It("should return error when file creation fails", func() {
				allResults := models.AllResults{}
				invalidPath := "/invalid/path/file.json"
				err := outputSvc.SaveAllResults(allResults, invalidPath)

				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("failed to create output file"))
			})
		})
	})
})
