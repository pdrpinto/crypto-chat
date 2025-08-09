package matchmaking

import "time"

const (
	initialTolerance = 5 * time.Millisecond
	incrementPeriod  = 3 * time.Second
	incrementStep    = 5 * time.Millisecond
	maxTolerance     = 300 * time.Millisecond
)

// ComputeTolerance retorna a tolerancia atual (diff de rtt permitida) com base no tempo decorrido
func ComputeTolerance(enqueueTime time.Time) time.Duration {
	elapsed := time.Since(enqueueTime)
	steps := int(elapsed / incrementPeriod)
	tolerance := initialTolerance + time.Duration(steps)*incrementStep
	if tolerance > maxTolerance {
		return maxTolerance
	}

	return tolerance
}
