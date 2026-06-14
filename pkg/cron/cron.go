package cron

import (
	"go-web-scaffold/pkg/logger"
	"sync"
	"time"
)

// Job 定时任务定义
type Job struct {
	Name     string
	Schedule string // cron 表达式
	Func     func()
}

// Scheduler 定时任务调度器
// 这是一个简化版本，生产环境建议使用 robfig/cron/v3
type Scheduler struct {
	jobs   []Job
	logger *logger.Logger
	stop   chan struct{}
	wg     sync.WaitGroup
}

// NewScheduler 创建调度器
func NewScheduler(log *logger.Logger) *Scheduler {
	return &Scheduler{
		jobs:   make([]Job, 0),
		logger: log,
		stop:   make(chan struct{}),
	}
}

// AddJob 添加定时任务
func (s *Scheduler) AddJob(job Job) {
	s.jobs = append(s.jobs, job)
	s.logger.Info("Cron job registered: %s [%s]", job.Name, job.Schedule)
}

// Start 启动调度器
func (s *Scheduler) Start() {
	s.logger.Info("Cron scheduler started with %d jobs", len(s.jobs))
	// 实际实现中应解析 cron 表达式并按时执行
	// 此处为简化示例，使用固定间隔
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	close(s.stop)
	s.wg.Wait()
	s.logger.Info("Cron scheduler stopped")
}

// RunInterval 按固定间隔运行任务（简化版）
func (s *Scheduler) RunInterval(name string, interval time.Duration, fn func()) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				func() {
					defer func() {
						if r := recover(); r != nil {
							s.logger.Error("Cron job '%s' panicked: %v", name, r)
						}
					}()
					fn()
				}()
			case <-s.stop:
				return
			}
		}
	}()
	s.logger.Info("Interval job started: %s (every %v)", name, interval)
}
