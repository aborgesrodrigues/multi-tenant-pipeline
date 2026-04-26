package main

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// ingest_events_total{schema_version,status}
	IngestEventsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "app",
			Subsystem: "ingest",
			Name:      "events_total",
			Help:      "Total number of ingested events.",
		},
		[]string{"schema_version", "status"},
	)

	// ingest_request_duration_seconds{route}
	IngestRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "app",
			Subsystem: "ingest",
			Name:      "request_duration_seconds",
			Help:      "Duration of ingest HTTP requests.",
			// Buckets customizados para APIs HTTP
			Buckets: []float64{
				0.005, 0.01, 0.025, 0.05,
				0.1, 0.25, 0.5, 1,
				2, 5,
			},
		},
		[]string{"route"},
	)

	// rate_limit_rejections_total{tenant}
	// RateLimitRejections = prometheus.NewCounterVec(
	// 	prometheus.CounterOpts{
	// 		Namespace: "app",
	// 		Subsystem: "rate_limit",
	// 		Name:      "rejections_total",
	// 		Help:      "Total number of rate limit rejections.",
	// 	},
	// 	[]string{"tenant"},
	// )

	// analytical_flush_batch_size
	// AnalyticalFlushBatchSize = prometheus.NewHistogram(
	// 	prometheus.HistogramOpts{
	// 		Namespace: "app",
	// 		Subsystem: "analytical",
	// 		Name:      "flush_batch_size",
	// 		Help:      "Batch size when flushing analytical events.",
	// 		Buckets:   prometheus.LinearBuckets(10, 10, 10),
	// 	},
	// )

	// dropped_duplicates_total{tenant}
	DroppedDuplicates = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "app",
			Subsystem: "dedup",
			Name:      "dropped_duplicates_total",
			Help:      "Total number of dropped duplicate events.",
		},
		[]string{"tenant"},
	)
)

func RegisterMetrics() {
	prometheus.MustRegister(
		IngestEventsTotal,
		IngestRequestDuration,
		// RateLimitRejections,
		// AnalyticalFlushBatchSize,
		DroppedDuplicates,
	)
}
