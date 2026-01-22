package collector

import (
	"go.uber.org/zap"
	"sync"
	"time"
)

type NormalizedMetric struct {
	Name      string
	Value     float64
	Labels    map[string]string
	Timestamp time.Time
}

// MetricRegistry stores latest metrics with concurrency safety.
type MetricRegistry struct {
	mtx    sync.RWMutex
	data   map[string]NormalizedMetric
	logger *zap.Logger
}

func NewMetricRegistry(logger *zap.Logger) *MetricRegistry {
	return &MetricRegistry{
		data:   make(map[string]NormalizedMetric),
		logger: logger,
	}
}

// makeKey creates a simple key from name and labels. For skeleton keep simple.
func makeKey(m NormalizedMetric) string {
	// WARNING: simple join - for production use canonical label ordering + escaping
	key := m.Name
	for k, v := range m.Labels {
		key += "|" + k + "=" + v
	}
	return key
}

func (r *MetricRegistry) Store(m NormalizedMetric) {
	k := makeKey(m)
	r.mtx.Lock()
	r.data[k] = m
	r.mtx.Unlock()
	r.logger.Sugar().Debugf("stored metric %s = %v", k, m.Value)
}

func (r *MetricRegistry) Snapshot() []NormalizedMetric {
	r.mtx.RLock()
	defer r.mtx.RUnlock()
	out := make([]NormalizedMetric, 0, len(r.data))
	for _, v := range r.data {
		out = append(out, v)
	}
	return out
}
