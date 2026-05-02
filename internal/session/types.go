package session

import (
	"time"
)

type SessionID string

type SessionKey string

type SessionLabel string

type MessageRole string

const (
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
	MessageRoleSystem    MessageRole = "system"
	MessageRoleTool      MessageRole = "tool"
)

type Message struct {
	ID        string
	Role      MessageRole
	Content   string
	Timestamp time.Time
	Metadata  map[string]interface{}
}

type Transcript struct {
	Messages []Message
}

type SessionArchiveReason string

const (
	SessionArchiveReset      SessionArchiveReason = "reset"
	SessionArchiveDeleted    SessionArchiveReason = "deleted"
	SessionArchiveRepaired   SessionArchiveReason = "repaired"
	SessionArchiveMigrated   SessionArchiveReason = "migrated"
)

type SessionLifecycleEvent string

const (
	SessionCreated   SessionLifecycleEvent = "session_created"
	SessionModified  SessionLifecycleEvent = "session_modified"
	SessionDeleted   SessionLifecycleEvent = "session_deleted"
	SessionAccessed  SessionLifecycleEvent = "session_accessed"
	SessionReset     SessionLifecycleEvent = "session_reset"
	SessionArchived  SessionLifecycleEvent = "session_archived"
)

type SessionTranscriptUpdate struct {
	SessionFile string
	SessionKey  string
	Message     interface{}
	MessageID   string
}

type SessionLifecycleEventData struct {
	SessionKey        string
	Reason            string
	ParentSessionKey  string
	Label             string
	DisplayName       string
}

type SessionLifecycleEventHandler func(event SessionLifecycleEvent, session *Session, data *SessionLifecycleEventData)

type SessionTranscriptListener func(update SessionTranscriptUpdate)

type Session struct {
	ID               SessionID
	Key              SessionKey
	Label            SessionLabel
	SessionFile      string
	AgentID          string
	CreatedAt        time.Time
	ModifiedAt       time.Time
	LastAccessed     time.Time
	Transcript       Transcript
	Metadata         map[string]interface{}
	IsArchived       bool
	ArchiveReason    SessionArchiveReason
}

type ArchivedSessionTranscript struct {
	SourcePath   string
	ArchivedPath string
}

type TranscriptCandidate struct {
	Path  string
	State string
}

type SessionStore interface {
	Create(session *Session) error
	Get(id SessionID) (*Session, error)
	GetByKey(key SessionKey) (*Session, error)
	Update(session *Session) error
	Delete(id SessionID) error
	List() ([]*Session, error)
	Exists(id SessionID) (bool, error)
	ExistsByKey(key SessionKey) (bool, error)
	GetByFile(sessionFile string) (*Session, error)
}

type SessionManager struct {
	store                SessionStore
	handlers             []SessionLifecycleEventHandler
	transcriptListeners  []SessionTranscriptListener
	sessionsDir          string
}

func NewSessionManager(store SessionStore, sessionsDir string) *SessionManager {
	return &SessionManager{
		store:               store,
		handlers:            make([]SessionLifecycleEventHandler, 0),
		transcriptListeners: make([]SessionTranscriptListener, 0),
		sessionsDir:         sessionsDir,
	}
}

func (m *SessionManager) RegisterLifecycleHandler(handler SessionLifecycleEventHandler) {
	m.handlers = append(m.handlers, handler)
}

func (m *SessionManager) RegisterTranscriptListener(listener SessionTranscriptListener) {
	m.transcriptListeners = append(m.transcriptListeners, listener)
}

func (m *SessionManager) emitLifecycleEvent(event SessionLifecycleEvent, session *Session, data *SessionLifecycleEventData) {
	for _, handler := range m.handlers {
		go handler(event, session, data)
	}
}

func (m *SessionManager) emitTranscriptUpdate(update SessionTranscriptUpdate) {
	for _, listener := range m.transcriptListeners {
		go listener(update)
	}
}

func (m *SessionManager) Create(session *Session) error {
	if session.ID == "" {
		session.ID = SessionID(generateID())
	}
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	if session.ModifiedAt.IsZero() {
		session.ModifiedAt = time.Now()
	}
	if session.LastAccessed.IsZero() {
		session.LastAccessed = time.Now()
	}
	if session.Metadata == nil {
		session.Metadata = make(map[string]interface{})
	}

	if err := m.store.Create(session); err != nil {
		return err
	}

	m.emitLifecycleEvent(SessionCreated, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
		Label:      string(session.Label),
	})
	return nil
}

func (m *SessionManager) Get(id SessionID) (*Session, error) {
	session, err := m.store.Get(id)
	if err != nil {
		return nil, err
	}

	session.LastAccessed = time.Now()
	m.store.Update(session)

	m.emitLifecycleEvent(SessionAccessed, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
	})
	return session, nil
}

func (m *SessionManager) GetByKey(key SessionKey) (*Session, error) {
	session, err := m.store.GetByKey(key)
	if err != nil {
		return nil, err
	}

	session.LastAccessed = time.Now()
	m.store.Update(session)

	m.emitLifecycleEvent(SessionAccessed, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
	})
	return session, nil
}

func (m *SessionManager) Update(session *Session) error {
	session.ModifiedAt = time.Now()
	session.LastAccessed = time.Now()

	if err := m.store.Update(session); err != nil {
		return err
	}

	m.emitLifecycleEvent(SessionModified, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
	})
	
	if session.SessionFile != "" {
		m.emitTranscriptUpdate(SessionTranscriptUpdate{
			SessionFile: session.SessionFile,
			SessionKey:  string(session.Key),
		})
	}
	
	return nil
}

func (m *SessionManager) Delete(id SessionID) error {
	session, err := m.store.Get(id)
	if err != nil {
		return err
	}

	if err := m.store.Delete(id); err != nil {
		return err
	}

	m.emitLifecycleEvent(SessionDeleted, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
		Reason:     "deleted",
	})
	return nil
}

func (m *SessionManager) List() ([]*Session, error) {
	return m.store.List()
}

func (m *SessionManager) Exists(id SessionID) (bool, error) {
	return m.store.Exists(id)
}

func (m *SessionManager) ExistsByKey(key SessionKey) (bool, error) {
	return m.store.ExistsByKey(key)
}

func (m *SessionManager) AddMessage(sessionID SessionID, message Message) error {
	session, err := m.Get(sessionID)
	if err != nil {
		return err
	}

	if message.ID == "" {
		message.ID = generateID()
	}
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}
	if message.Metadata == nil {
		message.Metadata = make(map[string]interface{})
	}

	session.Transcript.Messages = append(session.Transcript.Messages, message)
	if err := m.Update(session); err != nil {
		return err
	}
	
	if session.SessionFile != "" {
		m.emitTranscriptUpdate(SessionTranscriptUpdate{
			SessionFile: session.SessionFile,
			SessionKey:  string(session.Key),
			Message:     message,
			MessageID:   message.ID,
		})
	}
	
	return nil
}

func (m *SessionManager) GetTranscript(sessionID SessionID) (*Transcript, error) {
	session, err := m.Get(sessionID)
	if err != nil {
		return nil, err
	}
	return &session.Transcript, nil
}

func (m *SessionManager) Reset(sessionID SessionID) error {
	session, err := m.Get(sessionID)
	if err != nil {
		return err
	}
	
	session.Transcript = Transcript{Messages: []Message{}}
	session.ModifiedAt = time.Now()
	
	if err := m.store.Update(session); err != nil {
		return err
	}
	
	m.emitLifecycleEvent(SessionReset, session, &SessionLifecycleEventData{
		SessionKey: string(session.Key),
		Reason:     "reset",
	})
	
	return nil
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[int(time.Now().UnixNano()%int64(len(letters)))]
	}
	return string(b)
}
