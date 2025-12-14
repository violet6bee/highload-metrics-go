package main

type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

type AnalyticsResult struct {
	RollingAvg float64 `json:"rolling_avg"`
	ZScore     float64 `json:"z_score"`
	Anomaly    bool    `json:"anomaly"`
}