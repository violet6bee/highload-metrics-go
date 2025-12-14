package main

import (
	"math"
	"sync"
)

type Engine struct {
	windowSize int
	window     []float64
	result     AnalyticsResult
	mu         sync.Mutex
	inputCh    chan Metric
}

func NewEngine(windowSize int) *Engine {
	return &Engine{
		windowSize: windowSize,
		window:     make([]float64, 0, windowSize),
		inputCh:    make(chan Metric, 10000),
	}
}

func (e *Engine) Start() {
	go func() {
		for m := range e.inputCh {
			e.process(m)
		}
	}()
}

func (e *Engine) Submit(m Metric) {
	select {
	case e.inputCh <- m:
	default:
		// drop on overload
	}
}

func (e *Engine) GetResult() AnalyticsResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.result
}

func (e *Engine) process(m Metric) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.window = append(e.window, m.RPS)
	if len(e.window) > e.windowSize {
		e.window = e.window[1:]
	}

	avg := mean(e.window)
	std := stddev(e.window, avg)

	z := 0.0
	if std > 0 {
		z = (m.RPS - avg) / std
	}

	anomaly := math.Abs(z) > 2.0
	if anomaly {
		AnomaliesTotal.Inc()
	}

	e.result = AnalyticsResult{
		RollingAvg: avg,
		ZScore:     z,
		Anomaly:    anomaly,
	}
}

func mean(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func stddev(data []float64, mean float64) float64 {
	var sum float64
	for _, v := range data {
		diff := v - mean
		sum += diff * diff
	}
	return math.Sqrt(sum / float64(len(data)))
}