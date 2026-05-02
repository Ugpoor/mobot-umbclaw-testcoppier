package session

import (
	"sync"
)

type TranscriptEventBus struct {
	mu         sync.RWMutex
	listeners  []SessionTranscriptListener
}

func NewTranscriptEventBus() *TranscriptEventBus {
	return &TranscriptEventBus{
		listeners: make([]SessionTranscriptListener, 0),
	}
}

func (eb *TranscriptEventBus) OnTranscriptUpdate(listener SessionTranscriptListener) func() {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	
	eb.listeners = append(eb.listeners, listener)
	idx := len(eb.listeners) - 1
	
	return func() {
		eb.mu.Lock()
		defer eb.mu.Unlock()
		eb.listeners = append(eb.listeners[:idx], eb.listeners[idx+1:]...)
	}
}

func (eb *TranscriptEventBus) EmitTranscriptUpdate(update SessionTranscriptUpdate) {
	eb.mu.RLock()
	listeners := make([]SessionTranscriptListener, len(eb.listeners))
	copy(listeners, eb.listeners)
	eb.mu.RUnlock()
	
	for _, listener := range listeners {
		go func(l SessionTranscriptListener) {
			defer func() {
				recover()
			}()
			l(update)
		}(listener)
	}
}

func EmitTranscriptUpdateFromFile(sessionFile string, sessionKey string, message interface{}, messageID string) {
	globalTranscriptEventBus.EmitTranscriptUpdate(SessionTranscriptUpdate{
		SessionFile: sessionFile,
		SessionKey:  sessionKey,
		Message:     message,
		MessageID:   messageID,
	})
}

var globalTranscriptEventBus = NewTranscriptEventBus()

func RegisterGlobalTranscriptListener(listener SessionTranscriptListener) func() {
	return globalTranscriptEventBus.OnTranscriptUpdate(listener)
}

func EmitGlobalTranscriptUpdate(update SessionTranscriptUpdate) {
	globalTranscriptEventBus.EmitTranscriptUpdate(update)
}

type LifecycleEventBus struct {
	mu         sync.RWMutex
	handlers   []SessionLifecycleEventHandler
}

func NewLifecycleEventBus() *LifecycleEventBus {
	return &LifecycleEventBus{
		handlers: make([]SessionLifecycleEventHandler, 0),
	}
}

func (eb *LifecycleEventBus) OnLifecycleEvent(handler SessionLifecycleEventHandler) func() {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	
	eb.handlers = append(eb.handlers, handler)
	idx := len(eb.handlers) - 1
	
	return func() {
		eb.mu.Lock()
		defer eb.mu.Unlock()
		eb.handlers = append(eb.handlers[:idx], eb.handlers[idx+1:]...)
	}
}

func (eb *LifecycleEventBus) EmitLifecycleEvent(event SessionLifecycleEvent, session *Session, data *SessionLifecycleEventData) {
	eb.mu.RLock()
	handlers := make([]SessionLifecycleEventHandler, len(eb.handlers))
	copy(handlers, eb.handlers)
	eb.mu.RUnlock()
	
	for _, handler := range handlers {
		go func(h SessionLifecycleEventHandler) {
			defer func() {
				recover()
			}()
			h(event, session, data)
		}(handler)
	}
}

var globalLifecycleEventBus = NewLifecycleEventBus()

func RegisterGlobalLifecycleHandler(handler SessionLifecycleEventHandler) func() {
	return globalLifecycleEventBus.OnLifecycleEvent(handler)
}

func EmitGlobalLifecycleEvent(event SessionLifecycleEvent, session *Session, data *SessionLifecycleEventData) {
	globalLifecycleEventBus.EmitLifecycleEvent(event, session, data)
}
