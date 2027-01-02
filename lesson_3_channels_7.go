package main

import (
	"fmt"
)

type ServerMetric struct {
	Name  string  // Название метрики, например "memory_usage".
	Value float64 // На входе — байты, на выходе — мегабайты.
}

func bytesToMB(value float64) float64 {
	return value / 1_000_000
}

func transformMetrics(metrics <-chan ServerMetric, convert func(float64) float64) <-chan ServerMetric {
	outCh := make(chan ServerMetric)

	go func() {
		defer close(outCh)

		for metric := range metrics {
			metric.Value = convert(metric.Value)
			outCh <- metric
		}
	}()

	return outCh
}

func main() {
	metrics := make(chan ServerMetric)

	go func() {
		metrics <- ServerMetric{
		    Name:  "memory_usage",
		    Value: 500_000_000,
		}

		metrics <- ServerMetric{
		    Name:  "disk_usage",
		    Value: 1_500_000_000,
		}

		metrics <- ServerMetric{
		    Name:  "cache_size",
		    Value: 2_500_000,
		}

		close(metrics)
	}()

	for result := range transformMetrics(metrics, bytesToMB) {
		fmt.Printf("%s: %.2f MB\n", result.Name, result.Value)
	}
}
