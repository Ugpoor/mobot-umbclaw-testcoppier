package cron

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type CronScheduler struct {
	mu          sync.RWMutex
	jobs        map[CronJobID]*CronJob
	listeners   []CronEventListener
	timer       *time.Timer
	stopChan    chan struct{}
	running     bool
}

func NewCronScheduler() *CronScheduler {
	return &CronScheduler{
		jobs:      make(map[CronJobID]*CronJob),
		listeners: make([]CronEventListener, 0),
		stopChan:  make(chan struct{}),
	}
}

func (s *CronScheduler) RegisterListener(listener CronEventListener) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, listener)
}

func (s *CronScheduler) emitEvent(event *CronEvent) {
	s.mu.RLock()
	listeners := make([]CronEventListener, len(s.listeners))
	copy(listeners, s.listeners)
	s.mu.RUnlock()

	for _, listener := range listeners {
		go func(l CronEventListener) {
			defer func() {
				recover()
			}()
			l(event)
		}(listener)
	}
}

func generateCronJobID() CronJobID {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return CronJobID(time.Now().Format("20060102150405"))
	}
	return CronJobID(hex.EncodeToString(bytes))
}

func (s *CronScheduler) AddJob(create CronJobCreate) (*CronJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job := &CronJob{
		Id:            generateCronJobID(),
		Name:          create.Name,
		Description:   create.Description,
		Enabled:       create.Enabled,
		Schedule:      create.Schedule,
		SessionTarget: create.SessionTarget,
		WakeMode:      create.WakeMode,
		Payload:       create.Payload,
		Delivery:      create.Delivery,
		FailureAlert:  create.FailureAlert,
		State: &CronJobState{
			ConsecutiveErrors: 0,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if job.SessionTarget == "" {
		job.SessionTarget = CronSessionTargetMain
	}
	if job.WakeMode == "" {
		job.WakeMode = CronWakeModeNextHeartbeat
	}

	if job.Enabled {
		s.calculateNextRun(job)
	}

	s.jobs[job.Id] = job

	s.emitEvent(&CronEvent{
		Kind: CronEventKindJobAdded,
		JobId: job.Id,
		Job:   job,
		Time:  time.Now(),
	})

	s.scheduleNextRun()

	return job, nil
}

func (s *CronScheduler) UpdateJob(id CronJobID, patch CronJobPatch) (*CronJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[id]
	if !exists {
		return nil, nil
	}

	if patch.Name != nil {
		job.Name = *patch.Name
	}
	if patch.Description != nil {
		job.Description = *patch.Description
	}
	if patch.Enabled != nil {
		job.Enabled = *patch.Enabled
		if job.Enabled {
			s.calculateNextRun(job)
		}
	}
	if patch.Schedule != nil {
		job.Schedule = patch.Schedule
		if job.Enabled {
			s.calculateNextRun(job)
		}
	}
	if patch.SessionTarget != nil {
		job.SessionTarget = *patch.SessionTarget
	}
	if patch.WakeMode != nil {
		job.WakeMode = *patch.WakeMode
	}
	if patch.Payload != nil {
		job.Payload = patch.Payload
	}
	if patch.Delivery != nil {
		job.Delivery = patch.Delivery
	}
	if patch.FailureAlert != nil {
		job.FailureAlert = patch.FailureAlert
	}

	job.UpdatedAt = time.Now()

	s.emitEvent(&CronEvent{
		Kind: CronEventKindJobUpdated,
		JobId: job.Id,
		Job:   job,
		Time:  time.Now(),
	})

	s.scheduleNextRun()

	return job, nil
}

func (s *CronScheduler) RemoveJob(id CronJobID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[id]
	if !exists {
		return nil
	}

	delete(s.jobs, id)

	s.emitEvent(&CronEvent{
		Kind: CronEventKindJobRemoved,
		JobId: job.Id,
		Job:   job,
		Time:  time.Now(),
	})

	s.scheduleNextRun()

	return nil
}

func (s *CronScheduler) GetJob(id CronJobID) (*CronJob, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, exists := s.jobs[id]
	return job, exists
}

func (s *CronScheduler) ListJobs(options CronListOptions) CronListResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var jobs []*CronJob
	for _, job := range s.jobs {
		if !options.IncludeDisabled && !job.Enabled {
			continue
		}
		jobs = append(jobs, job)
	}

	totalCount := len(jobs)
	
	start := options.Offset
	end := options.Offset + options.Limit
	
	if start >= totalCount {
		return CronListResult{
			Jobs:       []*CronJob{},
			TotalCount: totalCount,
			HasMore:    false,
		}
	}
	
	if end > totalCount {
		end = totalCount
	}
	
	return CronListResult{
		Jobs:       jobs[start:end],
		TotalCount: totalCount,
		HasMore:    end < totalCount,
	}
}

func (s *CronScheduler) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	s.running = true
	s.scheduleNextRun()

	go s.runLoop()

	return nil
}

func (s *CronScheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	s.running = false
	close(s.stopChan)

	if s.timer != nil {
		s.timer.Stop()
	}
}

func (s *CronScheduler) Status() CronServiceStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var activeJobs []CronJobID
	var nextRunAt time.Time
	var lastRunAt time.Time

	for _, job := range s.jobs {
		if job.State.RunningAtMs > 0 {
			activeJobs = append(activeJobs, job.Id)
		}
		if job.State.NextRunAtMs > 0 {
			nextTime := time.UnixMilli(job.State.NextRunAtMs)
			if nextRunAt.IsZero() || nextTime.Before(nextRunAt) {
				nextRunAt = nextTime
			}
		}
		if job.State.LastRunAtMs > 0 {
			lastTime := time.UnixMilli(job.State.LastRunAtMs)
			if lastRunAt.IsZero() || lastTime.After(lastRunAt) {
				lastRunAt = lastTime
			}
		}
	}

	return CronServiceStatus{
		Running:    s.running,
		JobCount:   len(s.jobs),
		NextRunAt:  nextRunAt,
		LastRunAt:  lastRunAt,
		ActiveJobs: activeJobs,
	}
}

func (s *CronScheduler) RunJob(id CronJobID, mode string) (*CronRunOutcome, error) {
	s.mu.Lock()
	job, exists := s.jobs[id]
	if !exists {
		s.mu.Unlock()
		return nil, nil
	}

	if !job.Enabled && mode != "force" {
		s.mu.Unlock()
		return &CronRunOutcome{
			Status: CronRunStatusSkipped,
		}, nil
	}

	job.State.RunningAtMs = time.Now().UnixMilli()
	s.mu.Unlock()

	s.emitEvent(&CronEvent{
		Kind: CronEventKindJobRun,
		JobId: job.Id,
		Job:   job,
		Time:  time.Now(),
	})

	outcome := &CronRunOutcome{
		Status: CronRunStatusOk,
	}

	s.mu.Lock()
	job.State.LastRunAtMs = time.Now().UnixMilli()
	job.State.LastRunStatus = outcome.Status
	job.State.LastDurationMs = time.Now().UnixMilli() - job.State.RunningAtMs
	job.State.RunningAtMs = 0
	job.State.ConsecutiveErrors = 0

	if outcome.Status == CronRunStatusOk {
		s.calculateNextRun(job)
		s.emitEvent(&CronEvent{
			Kind:    CronEventKindJobSucceeded,
			JobId:   job.Id,
			Job:     job,
			Time:    time.Now(),
			Outcome: outcome,
		})
	} else {
		job.State.LastError = outcome.Error
		job.State.ConsecutiveErrors++
		s.emitEvent(&CronEvent{
			Kind:    CronEventKindJobFailed,
			JobId:   job.Id,
			Job:     job,
			Time:    time.Now(),
			Error:   outcome.Error,
			Outcome: outcome,
		})
	}

	job.UpdatedAt = time.Now()
	s.scheduleNextRun()
	s.mu.Unlock()

	return outcome, nil
}

func (s *CronScheduler) calculateNextRun(job *CronJob) {
	now := time.Now().UnixMilli()

	if job.Schedule == nil {
		return
	}

	switch job.Schedule.Kind {
	case CronScheduleKindEvery:
		if job.Schedule.EveryMs > 0 {
			if job.State.LastRunAtMs > 0 {
				job.State.NextRunAtMs = job.State.LastRunAtMs + job.Schedule.EveryMs
			} else {
				job.State.NextRunAtMs = now + job.Schedule.EveryMs
			}
			if job.Schedule.AnchorMs > 0 {
				job.State.NextRunAtMs = job.Schedule.AnchorMs + 
					((now - job.Schedule.AnchorMs) / job.Schedule.EveryMs + 1) * job.Schedule.EveryMs
			}
			if job.Schedule.StaggerMs > 0 {
				jitter := int64(float64(job.Schedule.StaggerMs) * (float64(time.Now().UnixNano()%1000) / 1000.0))
				job.State.NextRunAtMs += jitter
			}
		}
	case CronScheduleKindAt:
		if t, err := time.Parse(time.RFC3339, job.Schedule.At); err == nil {
			job.State.NextRunAtMs = t.UnixMilli()
		}
	}
}

func (s *CronScheduler) scheduleNextRun() {
	if !s.running {
		return
	}

	if s.timer != nil {
		s.timer.Stop()
	}

	var nextRunAtMs int64
	for _, job := range s.jobs {
		if !job.Enabled {
			continue
		}
		if job.State.NextRunAtMs == 0 {
			continue
		}
		if job.State.RunningAtMs > 0 {
			continue
		}
		if nextRunAtMs == 0 || job.State.NextRunAtMs < nextRunAtMs {
			nextRunAtMs = job.State.NextRunAtMs
		}
	}

	if nextRunAtMs == 0 {
		return
	}

	delay := time.UnixMilli(nextRunAtMs).Sub(time.Now())
	if delay < 0 {
		delay = 0
	}

	s.timer = time.AfterFunc(delay, func() {
		s.checkAndRunDueJobs()
	})
}

func (s *CronScheduler) runLoop() {
	for {
		select {
		case <-s.stopChan:
			return
		}
	}
}

func (s *CronScheduler) checkAndRunDueJobs() {
	s.mu.Lock()
	now := time.Now().UnixMilli()

	var dueJobs []*CronJob
	for _, job := range s.jobs {
		if !job.Enabled {
			continue
		}
		if job.State.NextRunAtMs == 0 {
			continue
		}
		if job.State.RunningAtMs > 0 {
			continue
		}
		if job.State.NextRunAtMs <= now {
			dueJobs = append(dueJobs, job)
		}
	}
	s.mu.Unlock()

	for _, job := range dueJobs {
		go func(j *CronJob) {
			s.RunJob(j.Id, "due")
		}(job)
	}
}

func (s *CronScheduler) WakeNow(text string) {
	s.mu.RLock()
	jobs := make([]*CronJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		if job.Enabled && job.WakeMode == CronWakeModeNow {
			jobs = append(jobs, job)
		}
	}
	s.mu.RUnlock()

	for _, job := range jobs {
		go func(j *CronJob) {
			s.RunJob(j.Id, "force")
		}(job)
	}
}
