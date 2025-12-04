package deviation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
)

var _ = Describe("Service", func() {
	var deviationSvc *Service

	BeforeEach(func() {
		deviationSvc = NewService(25.0) // 25% threshold
	})

	Describe("AnalyzeDeviations", func() {
		Context("when analyzing deviations", func() {
			It("should detect no deviation when times are within threshold", func() {
				implementations := []models.Implementation{
					{Name: "Fast", Success: true, ExecutionTime: 1.0},
					{Name: "Medium", Success: true, ExecutionTime: 1.2},
					{Name: "Slow", Success: true, ExecutionTime: 1.15},
				}

				alert := deviationSvc.AnalyzeDeviations(implementations)

				Expect(alert).To(BeNil())
			})

			It("should detect deviation when times exceed threshold", func() {
				implementations := []models.Implementation{
					{Name: "Fast", Success: true, ExecutionTime: 1.0},
					{Name: "Slow", Success: true, ExecutionTime: 2.0}, // 100% deviation
				}

				alert := deviationSvc.AnalyzeDeviations(implementations)

				Expect(alert).ToNot(BeNil())
				Expect(alert.FastestTime).To(Equal(1.0))
				Expect(alert.SlowestTime).To(Equal(2.0))
				Expect(alert.MaxDeviation).To(Equal(100.0))
				Expect(alert.DeviationCount).To(Equal(1))
				Expect(alert.Warning).To(ContainSubstring("PERFORMANCE DEVIATION ALERT"))
				Expect(alert.DeviationDetails).To(HaveLen(1))
				Expect(alert.DeviationDetails[0].Implementation).To(Equal("Slow"))
				Expect(alert.DeviationDetails[0].Severity).To(Equal("critical"))
			})

			It("should ignore failed implementations", func() {
				implementations := []models.Implementation{
					{Name: "Fast", Success: true, ExecutionTime: 1.0},
					{Name: "Failed", Success: false},
					{Name: "Slow", Success: true, ExecutionTime: 2.0},
				}

				alert := deviationSvc.AnalyzeDeviations(implementations)

				Expect(alert).ToNot(BeNil())
				Expect(alert.FastestTime).To(Equal(1.0))
				Expect(alert.SlowestTime).To(Equal(2.0))
			})

			It("should return nil with insufficient successful implementations", func() {
				implementations := []models.Implementation{
					{Name: "Only", Success: true, ExecutionTime: 1.0},
					{Name: "Failed", Success: false},
				}

				alert := deviationSvc.AnalyzeDeviations(implementations)

				Expect(alert).To(BeNil())
			})

			It("should classify deviation severity correctly", func() {
				implementations := []models.Implementation{
					{Name: "Fast", Success: true, ExecutionTime: 1.0},
					{Name: "Minor", Success: true, ExecutionTime: 1.05},   // 5% - minor
					{Name: "Moderate", Success: true, ExecutionTime: 1.15}, // 15% - moderate
					{Name: "Major", Success: true, ExecutionTime: 1.40},    // 40% - major
					{Name: "Critical", Success: true, ExecutionTime: 2.0},  // 100% - critical
				}

				alert := deviationSvc.AnalyzeDeviations(implementations)

				Expect(alert).ToNot(BeNil())
				Expect(alert.DeviationDetails).To(HaveLen(3)) // Only those exceeding 25% threshold
				
				// Find details by implementation name
				var moderateDetail, majorDetail, criticalDetail models.DeviationDetail
				for _, detail := range alert.DeviationDetails {
					switch detail.Implementation {
					case "Moderate":
						moderateDetail = detail
					case "Major":
						majorDetail = detail
					case "Critical":
						criticalDetail = detail
					}
				}
				
				Expect(moderateDetail.Severity).To(Equal("moderate"))
				Expect(majorDetail.Severity).To(Equal("major"))
				Expect(criticalDetail.Severity).To(Equal("critical"))
			})
		})
	})

	Describe("getDeviationSeverity", func() {
		It("should classify severity correctly", func() {
			Expect(deviationSvc.getDeviationSeverity(5.0)).To(Equal("minor"))
			Expect(deviationSvc.getDeviationSeverity(15.0)).To(Equal("moderate"))
			Expect(deviationSvc.getDeviationSeverity(35.0)).To(Equal("major"))
			Expect(deviationSvc.getDeviationSeverity(60.0)).To(Equal("critical"))
		})
	})
})
