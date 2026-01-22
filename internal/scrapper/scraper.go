package scrapper

import (
	"context"
	"github.com/hadoop-exporter/internal/collector"
	"github.com/hadoop-exporter/internal/config"
	"go.uber.org/zap"
	"sync"
	"time"
)

// Manager coordinates periodic scraping
type Manager struct {
	cfg    *config.Config
	reg    *collector.MetricRegistry
	logger *zap.Logger

	wg sync.WaitGroup
}

func NewManager(cfg *config.Config, reg *collector.MetricRegistry, logger *zap.Logger) *Manager {
	return &Manager{
		cfg:    cfg,
		reg:    reg,
		logger: logger,
	}
}

func (m *Manager) Run(ctx context.Context) {
	interval := m.cfg.ScrapeInterval
	if interval <= 0 {
		interval = 15 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	m.scrapeOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			m.logger.Sugar().Info("scraper manager context canceled")
			m.wg.Wait()
			return
		case <-ticker.C:
			m.scrapeOnce(ctx)
		}
	}
}

func (m *Manager) scrapeOnce(ctx context.Context) {
	m.logger.Sugar().Debug("start scrape cycle")

	now := time.Now()

	m.reg.Store(collector.NormalizedMetric{
		Name:  "hadoop_cluster_capacity_used_bytes",
		Value: 1234567890,
		Labels: map[string]string{
			"cluster": m.cfg.ClusterName,
		},
		Timestamp: now,
	})
	m.logger.Sugar().Info("scrape cycle finished")
}
