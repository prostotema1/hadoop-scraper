package collector

import (
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

type ExporterCollector struct {
	reg    *MetricRegistry
	logger *zap.Logger
}

func NewExporterCollector(reg *MetricRegistry, logger *zap.Logger) *ExporterCollector {
	return &ExporterCollector{reg: reg, logger: logger}
}

func (c *ExporterCollector) Describe(ch chan<- *prometheus.Desc) {
	// dynamic metrics: no static descriptors
}

func (c *ExporterCollector) Collect(ch chan<- prometheus.Metric) {
	snapshot := c.reg.Snapshot()
	for _, m := range snapshot {
		labels := make([]string, 0, len(m.Labels)*2)
		for k, v := range m.Labels {
			labels = append(labels, k, v)
		}
		desc := prometheus.NewDesc(
			prometheus.BuildFQName("hadoop", "", m.Name),
			"Normalized Hadoop metric "+m.Name,
			nil,
			nil,
		)
		metric, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, m.Value)
		if err != nil {
			c.logger.Sugar().Warnf("failed to create const metric %s: %v", m.Name, err)
			continue
		}
		ch <- metric

		c.logger.Sugar().Debugf("collected metric %s=%v", m.Name, m.Value)
	}
	_ = fmt.Errorf
}
