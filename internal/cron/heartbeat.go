package cron

import (
	"sync"
	"time"
)

type HeartbeatState string

const (
	HeartbeatStateOk       HeartbeatState = "ok"
	HeartbeatStateWarning  HeartbeatState = "warning"
	HeartbeatStateError    HeartbeatState = "error"
	HeartbeatStateMissing  HeartbeatState = "missing"
)

type HeartbeatPolicy struct {
	IntervalMs      int64
	TimeoutMs       int64
	WarningAfter    int64
	ErrorAfter      int64
	CooldownMs      int64
}

type HeartbeatRecord struct {
	JobId        CronJobID
	State        HeartbeatState
	LastBeatAtMs int64
	NextBeatAtMs int64
	ConsecutiveMisses int
	LastError    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type HeartbeatRunner struct {
	mu            sync.RWMutex
	scheduler     *CronScheduler
	policy        *HeartbeatPolicy
	records       map[CronJobID]*HeartbeatRecord
	listeners     []HeartbeatEventListener
	ticker        *time.Ticker
	stopChan      chan struct{}
	running       bool
}

type HeartbeatEventListener func(record *HeartbeatRecord, oldState HeartbeatState, newState HeartbeatState)

func NewHeartbeatPolicy() *HeartbeatPolicy {
	return &HeartbeatPolicy{
		IntervalMs:   60000,
		TimeoutMs:    300000,
		WarningAfter: 2,
		ErrorAfter:   5,
		CooldownMs:   300000,
	}
}

func NewHeartbeatRunner(scheduler *CronScheduler, policy *HeartbeatPolicy) *HeartbeatRunner {
	if policy == nil {
		policy = NewHeartbeatPolicy()
	}
	return &HeartbeatRunner{
		scheduler: scheduler,
		policy:    policy,
		records:   make(map[CronJobID]*HeartbeatRecord),
		listeners: make([]HeartbeatEventListener, 0),
		stopChan:  make(chan struct{}),
	}
}

func (h *HeartbeatRunner) RegisterListener(listener HeartbeatEventListener) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.listeners = append(h.listeners, listener)
}

func (h *HeartbeatRunner) emitEvent(record *HeartbeatRecord, oldState HeartbeatState, newState HeartbeatState) {
	h.mu.RLock()
	listeners := make([]HeartbeatEventListener, len(h.listeners))
	copy(listeners, h.listeners)
	h.mu.RUnlock()

	for _, listener := range listeners {
		go func(l HeartbeatEventListener) {
			defer func() {
				recover()
			}()
			l(record, oldState, newState)
		}(listener)
	}
}

func (h *HeartbeatRunner) Start() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.running {
		return
	}

	h.running = true
	h.ticker = time.NewTicker(time.Duration(h.policy.IntervalMs) * time.Millisecond)

	go h.runLoop()
}

func (h *HeartbeatRunner) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.running {
		return
	}

	h.running = false
	close(h.stopChan)

	if h.ticker != nil {
		h.ticker.Stop()
	}
}

func (h *HeartbeatRunner) RegisterJob(jobId CronJobID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	h.records[jobId] = &HeartbeatRecord{
		JobId:        jobId,
		State:        HeartbeatStateOk,
		LastBeatAtMs: now.UnixMilli(),
		NextBeatAtMs: now.UnixMilli() + h.policy.IntervalMs,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (h *HeartbeatRunner) UnregisterJob(jobId CronJobID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.records, jobId)
}

func (h *HeartbeatRunner) RecordBeat(jobId CronJobID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	record, exists := h.records[jobId]
	if !exists {
		return
	}

	oldState := record.State
	now := time.Now()

	record.LastBeatAtMs = now.UnixMilli()
	record.NextBeatAtMs = now.UnixMilli() + h.policy.IntervalMs
	record.ConsecutiveMisses = 0
	record.UpdatedAt = now

	if oldState != HeartbeatStateOk {
		record.State = HeartbeatStateOk
		record.LastError = ""
		h.emitEvent(record, oldState, HeartbeatStateOk)
	}
}

func (h *HeartbeatRunner) GetRecord(jobId CronJobID) (*HeartbeatRecord, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	record, exists := h.records[jobId]
	return record, exists
}

func (h *HeartbeatRunner) GetAllRecords() map[CronJobID]*HeartbeatRecord {
	h.mu.RLock()
	defer h.mu.RUnlock()

	records := make(map[CronJobID]*HeartbeatRecord, len(h.records))
	for id, record := range h.records {
		records[id] = record
	}
	return records
}

func (h *HeartbeatRunner) runLoop() {
	for {
		select {
		case <-h.ticker.C:
			h.checkHeartbeats()
		case <-h.stopChan:
			return
		}
	}
}

func (h *HeartbeatRunner) checkHeartbeats() {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now().UnixMilli()

	for jobId, record := range h.records {
		if record.NextBeatAtMs > now {
			continue
		}

		oldState := record.State
		record.ConsecutiveMisses++
		record.UpdatedAt = time.Now()

		newState := h.calculateState(record)

		if newState != oldState {
			record.State = newState
			if newState == HeartbeatStateError || newState == HeartbeatStateMissing {
				record.LastError = "heartbeat missed"
			}
			h.emitEvent(record, oldState, newState)
		}
	}
}

func (h *HeartbeatRunner) calculateState(record *HeartbeatRecord) HeartbeatState {
	if record.ConsecutiveMisses == 0 {
		return HeartbeatStateOk
	}

	if record.ConsecutiveMisses >= int(h.policy.ErrorAfter) {
		return HeartbeatStateError
	}

	if record.ConsecutiveMisses >= int(h.policy.WarningAfter) {
		return HeartbeatStateWarning
	}

	return HeartbeatStateOk
}

func (h *HeartbeatRunner) ResetJob(jobId CronJobID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	record, exists := h.records[jobId]
	if !exists {
		return
	}

	oldState := record.State
	now := time.Now()

	record.State = HeartbeatStateOk
	record.LastBeatAtMs = now.UnixMilli()
	record.NextBeatAtMs = now.UnixMilli() + h.policy.IntervalMs
	record.ConsecutiveMisses = 0
	record.LastError = ""
	record.UpdatedAt = now

	if oldState != HeartbeatStateOk {
		h.emitEvent(record, oldState, HeartbeatStateOk)
	}
}
