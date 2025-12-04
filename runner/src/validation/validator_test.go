package validation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
)

var _ = Describe("Service", func() {
	var validator *Service

	BeforeEach(func() {
		validator = NewService()
	})

	Describe("ValidateOutput", func() {
		Context("when validating valid output", func() {
			It("should return valid result for correct output", func() {
				output := `Total Execution Time: 1.234 seconds
Total Revenue by Region:
- key-0: $1000.00
- key-1: $2000.00
- key-2: $3000.00
- key-3: $4000.00
- key-4: $5000.00
- key-5: $6000.00
- key-6: $7000.00
- key-7: $8000.00
- key-8: $9000.00
- key-9: $10000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeTrue())
				Expect(result.HasExecutionTime).To(BeTrue())
				Expect(result.ExpectedRevenues).To(Equal(10))
				Expect(result.ActualRevenues).To(Equal(10))
				Expect(result.Issues).To(BeEmpty())
				Expect(result.MissingRegions).To(BeEmpty())
				Expect(result.ExtraRegions).To(BeEmpty())
			})
		})

		Context("when validating invalid output", func() {
			It("should detect missing execution time", func() {
				output := `Total Revenue by Region:
- key-0: $1000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.HasExecutionTime).To(BeFalse())
				Expect(result.Issues).To(ContainElement("Missing execution time output"))
			})

			It("should detect missing regions", func() {
				output := `Total Execution Time: 1.234 seconds
Total Revenue by Region:
- key-0: $1000.00
- key-1: $2000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.ActualRevenues).To(Equal(2))
				Expect(result.MissingRegions).To(HaveLen(8))
				Expect(result.Issues).To(ContainElement(ContainSubstring("Missing regions")))
			})

			It("should detect extra regions", func() {
				output := `Total Execution Time: 1.234 seconds
Total Revenue by Region:
- key-0: $1000.00
- key-10: $2000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.ExtraRegions).To(ContainElement("key-10"))
				Expect(result.Issues).To(ContainElement(ContainSubstring("Extra regions")))
			})

			It("should detect negative revenue", func() {
				output := `Total Execution Time: 1.234 seconds
Total Revenue by Region:
- key-0: $-1000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.Issues).To(ContainElement(ContainSubstring("Negative revenue")))
			})

			It("should detect unreasonably high revenue", func() {
				output := `Total Execution Time: 1.234 seconds
Total Revenue by Region:
- key-0: $1000000000000000.00`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.Issues).To(ContainElement(ContainSubstring("Unreasonably high revenue")))
			})

			It("should handle no revenue data", func() {
				output := `Total Execution Time: 1.234 seconds
No revenue data here`

				result := validator.ValidateOutput(output)

				Expect(result.Valid).To(BeFalse())
				Expect(result.Issues).To(ContainElement("No revenue data found in output"))
			})
		})
	})
})
