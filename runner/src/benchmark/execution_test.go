package benchmark

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
	"billion-rows-runner/src/validation"
)

type mockExecutor struct {
	commands    []string
	outputs     map[string]string
	errors      map[string]error
	buildError  error
	runError    error
	runOutput   string
}

func (me *mockExecutor) RunCommand(cmd, dir string) error {
	me.commands = append(me.commands, cmd)
	if me.buildError != nil && cmd == "make build" {
		return me.buildError
	}
	if err, exists := me.errors[cmd]; exists {
		return err
	}
	return nil
}

func (me *mockExecutor) RunCommandWithOutput(cmd, dir string) (string, error) {
	me.commands = append(me.commands, cmd)
	if me.runError != nil {
		return "", me.runError
	}
	if output, exists := me.outputs[cmd]; exists {
		return output, nil
	}
	if me.runOutput != "" {
		return me.runOutput, nil
	}
	return "Total Execution Time: 1.0 seconds", nil
}

var _ = Describe("ExecutionService", func() {
	var (
		mockExec  *mockExecutor
		validator *validation.Service
		svc       *ExecutionService
	)

	BeforeEach(func() {
		mockExec = &mockExecutor{
			commands: []string{},
			outputs:  make(map[string]string),
			errors:   make(map[string]error),
		}
		validator = validation.NewService()
		svc = NewExecutionService(mockExec, validator, ".", false, false)
	})

	Describe("Run", func() {
		Context("when running implementations", func() {
			It("should successfully execute and parse output", func() {
				mockExec.runOutput = "Total Execution Time: 2.5 seconds\n- key-0: $100.00"
				svc = NewExecutionService(mockExec, validator, ".", false, true)
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeTrue())
				Expect(result.ExecutionTime).To(Equal(2.5))
				Expect(result.ValidationResult).ToNot(BeNil())
				Expect(mockExec.commands).To(ContainElement("make build"))
				Expect(mockExec.commands).To(ContainElement("make run INPUT=thousand"))
			})

			It("should handle build failures", func() {
				mockExec.buildError = errors.New("build failed")
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeFalse())
				Expect(result.Error).To(ContainSubstring("Build failed"))
				Expect(result.ExecutionTime).To(BeZero())
			})

			It("should handle run failures", func() {
				mockExec.runError = errors.New("run failed")
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeFalse())
				Expect(result.Error).To(ContainSubstring("Run failed"))
				Expect(result.ExecutionTime).To(BeZero())
			})

			It("should use elapsed time when execution time not found in output", func() {
				mockExec.runOutput = "No execution time in this output"
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeTrue())
				Expect(result.ExecutionTime).To(BeNumerically(">", 0))
			})

			It("should handle validation when enabled", func() {
				mockExec.runOutput = "Total Execution Time: 1.0 seconds\n- key-0: $100.00"
				svc = NewExecutionService(mockExec, validator, ".", false, true)
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeTrue())
				Expect(result.ValidationResult).ToNot(BeNil())
				Expect(result.Revenue).ToNot(BeEmpty())
			})

			It("should skip validation when disabled", func() {
				mockExec.runOutput = "Total Execution Time: 1.0 seconds"
				svc = NewExecutionService(mockExec, validator, ".", false, false)
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeTrue())
				Expect(result.ValidationResult).To(BeNil())
			})

			It("should handle verbose mode", func() {
				mockExec.runOutput = "Total Execution Time: 1.0 seconds"
				svc = NewExecutionService(mockExec, validator, ".", true, false)
				
				impl := models.Implementation{Name: "Test", Path: "test"}
				result := svc.Run(impl, "thousand")
				
				Expect(result.Success).To(BeTrue())
				// In verbose mode, build output should be shown
			})
		})
	})
})
