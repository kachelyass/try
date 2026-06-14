package service

import "time"

type NoopMetrics struct{}

func (NoopMetrics) ObserveOperation(_, _ string, _ time.Duration) {}
