package deviation

import (
	"encoding/json"
	"fmt"
	"math"
	"os"

	"billion-rows-runner/pkg/colors"
	"billion-rows-runner/src/models"
)

// HistoryService manages historical benchmark data
type HistoryService struct {
	filename  string
	threshold float64
}

// NewHistoryService creates a new history service
func NewHistoryService(filename string, threshold float64) *HistoryService {
	return &HistoryService{
		filename:  filename,
		threshold: threshold,
	}
}

// Load loads historical results from file
func (h *HistoryService) Load() *models.HistoricalResults {
	historical := &models.HistoricalResults{
		Results: make(map[string]map[string][]float64),
	}

	if h.filename == "" {
		return historical
	}

	file, err := os.Open(h.filename)
	if err != nil {
		return historical // File doesn't exist yet
	}
	defer file.Close()

	json.NewDecoder(file).Decode(historical)
	return historical
}

// Save saves historical results to file
func (h *HistoryService) Save(historical *models.HistoricalResults) {
	if h.filename == "" {
		return
	}

	file, err := os.Create(h.filename)
	if err != nil {
		fmt.Printf("%s Could not save historical results: %v\n", colors.Warning("Warning:"), err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(historical)
}

// Update updates historical data with new results (before adding current run)
func (h *HistoryService) Update(historical *models.HistoricalResults, result models.BenchmarkResult) {
	if historical.Results[result.Input] == nil {
		historical.Results[result.Input] = make(map[string][]float64)
	}

	for _, impl := range result.Implementations {
		if impl.Success {
			historical.Results[result.Input][impl.Name] = append(
				historical.Results[result.Input][impl.Name],
				impl.ExecutionTime,
			)

			// Keep only last 10 runs
			if len(historical.Results[result.Input][impl.Name]) > 10 {
				historical.Results[result.Input][impl.Name] = historical.Results[result.Input][impl.Name][1:]
			}
		}
	}
}

// AnalyzeHistoricalDeviations compares current results against historical data for each language
func (h *HistoryService) AnalyzeHistoricalDeviations(historical *models.HistoricalResults, result models.BenchmarkResult) {
	if historical.Results[result.Input] == nil {
		return
	}

	fmt.Println("\n" + colors.Header("=== HISTORICAL DEVIATION CHECK ==="))
	
	hasDeviations := false
	for _, impl := range result.Implementations {
		if !impl.Success {
			continue
		}

		times, exists := historical.Results[result.Input][impl.Name]
		if !exists || len(times) < 2 { // Need at least 2 historical runs for comparison
			if h.isVerbose() {
				fmt.Printf("📊 %s: No historical data for comparison\n", impl.Name)
			}
			continue
		}

		// Calculate statistics from historical runs (excluding current)
		historicalTimes := times
		if len(times) > 0 {
			// Remove current run if it's already been added
			historicalTimes = times[:len(times)-1]
		}

		if len(historicalTimes) == 0 {
			continue
		}

		// Calculate average and standard deviation of historical times
		sum := 0.0
		for _, t := range historicalTimes {
			sum += t
		}
		avg := sum / float64(len(historicalTimes))

		variance := 0.0
		for _, t := range historicalTimes {
			variance += math.Pow(t-avg, 2)
		}
		stdDev := math.Sqrt(variance / float64(len(historicalTimes)))

		// Compare current time against historical performance
		currentTime := impl.ExecutionTime
		deviation := math.Abs(currentTime - avg)
		deviationPercent := (deviation / avg) * 100

		// Determine if this is a significant deviation
		isSignificant := false
		if len(historicalTimes) >= 3 {
			// Use 2 standard deviations as threshold with minimum 3 runs
			isSignificant = deviation > 2*stdDev
		}
		
		// Also flag if it exceeds the configured percentage threshold
		if deviationPercent > h.threshold {
			isSignificant = true
		}

		if isSignificant {
			hasDeviations = true
			direction := "SLOWER"
			emoji := "🐌"
			if currentTime < avg {
				direction = "FASTER"
				emoji = "🚀"
			}
			
			// Color code based on severity
			colorFunc := colors.GetDeviationColor(deviationPercent)
			
			// Additional context
			runsCount := len(historicalTimes)
			minTime := historicalTimes[0]
			maxTime := historicalTimes[0]
			for _, t := range historicalTimes {
				if t < minTime {
					minTime = t
				}
				if t > maxTime {
					maxTime = t
				}
			}

			fmt.Printf("%s %s: Current %s%.3fs%s vs Historical avg %.3fs (±%.3fs)\n",
				emoji,
				impl.Name,
				colorFunc(""),
				currentTime,
				colors.Success(""),
				avg,
				stdDev)
			
			fmt.Printf("  └─ %s %.1f%% %s than usual! (Historical range: %.3fs-%.3fs, %d runs)\n",
				colors.FormatDeviation(deviationPercent, direction),
				deviationPercent,
				strings.ToLower(direction),
				minTime,
				maxTime,
				runsCount)
		}
	}

	if !hasDeviations {
		fmt.Printf("✅ %s No significant performance deviations detected\n", 
			colors.Success("All implementations within expected range."))
	}
}

// AnalyzeRegressions specifically looks for performance regressions
func (h *HistoryService) AnalyzeRegressions(historical *models.HistoricalResults, result models.BenchmarkResult) []models.RegressionAlert {
	var regressions []models.RegressionAlert

	if historical.Results[result.Input] == nil {
		return regressions
	}

	for _, impl := range result.Implementations {
		if !impl.Success {
			continue
		}

		times, exists := historical.Results[result.Input][impl.Name]
		if !exists || len(times) < 3 {
			continue
		}

		// Take last 5 runs for trend analysis
		recentRuns := times
		if len(times) > 5 {
			recentRuns = times[len(times)-5:]
		}

		// Check if there's a consistent upward trend (regression)
		if h.detectRegression(recentRuns, impl.ExecutionTime) {
			regression := models.RegressionAlert{
