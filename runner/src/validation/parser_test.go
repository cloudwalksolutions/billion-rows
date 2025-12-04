package validation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Parser", func() {
	Describe("ParseExecutionTime", func() {
		Context("when parsing execution time", func() {
			It("should extract time from valid output", func() {
				output := "Total Execution Time: 1.234567 seconds"
				time := ParseExecutionTime(output)
				Expect(time).To(Equal(1.234567))
			})

			It("should handle integer times", func() {
				output := "Total Execution Time: 5 seconds"
				time := ParseExecutionTime(output)
				Expect(time).To(Equal(5.0))
			})

			It("should return 0 for invalid output", func() {
				output := "No time here"
				time := ParseExecutionTime(output)
				Expect(time).To(Equal(0.0))
			})

			It("should return 0 for invalid time format", func() {
				output := "Total Execution Time: invalid seconds"
				time := ParseExecutionTime(output)
				Expect(time).To(Equal(0.0))
			})
		})
	})

	Describe("ParseRevenues", func() {
		Context("when parsing revenue data", func() {
			It("should extract revenues from valid output", func() {
				output := `- key-0: $1000.00
- key-1: $2000.50
- key-2: $3,000.75`

				revenues, issues := ParseRevenues(output)

				Expect(issues).To(BeEmpty())
				Expect(revenues).To(HaveKey("key-0"))
				Expect(revenues).To(HaveKey("key-1"))
				Expect(revenues).To(HaveKey("key-2"))
				Expect(revenues["key-0"]).To(Equal(1000.00))
				Expect(revenues["key-1"]).To(Equal(2000.50))
				Expect(revenues["key-2"]).To(Equal(3000.75))
			})

			It("should handle revenues without dollar signs", func() {
				output := "- key-0: 1000.00"

				revenues, issues := ParseRevenues(output)

				Expect(issues).To(BeEmpty())
				Expect(revenues["key-0"]).To(Equal(1000.00))
			})

			It("should report no revenue data found", func() {
				output := "No revenue data here"

				revenues, issues := ParseRevenues(output)

				Expect(revenues).To(BeEmpty())
				Expect(issues).To(ContainElement("No revenue data found in output"))
			})

			It("should handle invalid revenue formats", func() {
				output := "- key-0: $invalid.amount"

				revenues, issues := ParseRevenues(output)

				Expect(revenues).To(BeEmpty())
				Expect(issues).To(ContainElement(ContainSubstring("Invalid revenue format")))
			})

			It("should handle mixed valid and invalid revenues", func() {
				output := `- key-0: $1000.00
- key-1: $invalid
- key-2: $2000.00`

				revenues, issues := ParseRevenues(output)

				Expect(revenues).To(HaveLen(2))
				Expect(revenues["key-0"]).To(Equal(1000.00))
				Expect(revenues["key-2"]).To(Equal(2000.00))
				Expect(issues).To(HaveLen(1))
				Expect(issues[0]).To(ContainSubstring("Invalid revenue format for key-1"))
			})
		})
	})
})
