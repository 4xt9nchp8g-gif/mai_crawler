package main

import "sync/atomic"

type Stats struct {
	totalTasks  atomic.Int64
	failedTasks atomic.Int64
}

func (s *Stats) IncTotal() {
	s.totalTasks.Add(1)
}

func (s *Stats) IncFailed() {
	s.failedTasks.Add(1)
}

func (s *Stats) GetMetrics() (int64, int64) {
	return s.totalTasks.Load(), s.failedTasks.Load()
}
