package normalizer

import (
	"github.com/hadoop-exporter/internal/collector"
	"time"
)

// Normalizer converts raw scraped data to normalized metrics.
// For skeleton this is a placeholder.
type Normalizer struct{}

// NewNormalizer creates a normalizer instance (extendable).
func NewNormalizer() *Normalizer {
	return &Normalizer{}
}

// Normalize is a placeholder: real implementation will parse beans/rest JSON.
func (n *Normalizer) Normalize(raw map[string]interface{}) []collector.NormalizedMetric {
	// TODO: implement mapping rules
	return []collector.NormalizedMetric{
		{
			Name:      "hadoop_demo_metric",
			Value:     1,
			Labels:    map[string]string{"demo": "true"},
			Timestamp: time.Now(),
		},
	}
}
