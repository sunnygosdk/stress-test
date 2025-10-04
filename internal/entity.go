package internal

import "time"

// StressResult representa o Resultado do Stress Test.
type StressResult struct {
	StatusCode int
	Duration   time.Duration
	Error      error
}
