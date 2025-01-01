package monitor

type UsageMetrics struct {
	TotalItems int
	Hits       int
	Misses     int
}

// CalculateHitRate calculates the percentage of cache hits
func (u UsageMetrics) CalculateHitRate() float64 {
	if u.Hits+u.Misses == 0 {
		return 0.0
	}
	return (float64(u.Hits) / float64(u.Hits+u.Misses)) * 100
}

// Print prints usage statistics
func (u UsageMetrics) Print() string {
	return "UsageMetrics: Hits = " +
	fmt.Sprintf("%d", u.Hits) +
	", Misses = " + fmt.Sprintf("%d", u.Misses) +
	", HitRate = " + fmt.Sprintf("%.2f%%", u.CalculateHitRate())
}