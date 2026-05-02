package session

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog/log"
)

type SQLiteSessionStore struct {
	db      *sql.DB
	dbPath  string
	mu      sync.RWMutex
}

func NewSQLiteSessionStore(dbPath string) (*SQLiteSessionStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open session database: %w", err)
	}

	store := &SQLiteSessionStore{
		db:     db,
		dbPath: dbPath,
	}

	if err := store.ensureSchema(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *SQLiteSessionStore) ensureSchema() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	schema := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			key TEXT UNIQUE,
			label TEXT,
			session_file TEXT,
			agent_id TEXT,
			created_at DATETIME,
			modified_at DATETIME,
			last_accessed DATETIME,
			transcript_json TEXT,
			metadata_json TEXT,
			is_archived BOOLEAN DEFAULT 0,
			archive_reason TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_key ON sessions(key)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_modified ON sessions(modified_at)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_file ON sessions(session_file)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_archived ON sessions(is_archived)`,
	}

	for _, stmt := range schema {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

func (s *SQLiteSessionStore) Create(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	transcriptJSON, err := json.Marshal(session.Transcript)
	if err != nil {
		return err
	}

	metadataJSON, err := json.Marshal(session.Metadata)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO sessions (
			id, key, label, session_file, agent_id,
			created_at, modified_at, last_accessed, 
			transcript_json, metadata_json, is_archived, archive_reason
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, string(session.ID), string(session.Key), string(session.Label),
		session.SessionFile, session.AgentID,
		session.CreatedAt, session.ModifiedAt, session.LastAccessed,
		transcriptJSON, metadataJSON, session.IsArchived, string(session.ArchiveReason))

	return err
}

func (s *SQLiteSessionStore) Get(id SessionID) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var session Session
	var transcriptJSON, metadataJSON []byte
	var archiveReason sql.NullString

	err := s.db.QueryRow(`
		SELECT id, key, label, session_file, agent_id,
		       created_at, modified_at, last_accessed,
		       transcript_json, metadata_json, is_archived, archive_reason
		FROM sessions WHERE id = ?
	`, string(id)).Scan(
		&session.ID, &session.Key, &session.Label,
		&session.SessionFile, &session.AgentID,
		&session.CreatedAt, &session.ModifiedAt, &session.LastAccessed,
		&transcriptJSON, &metadataJSON, &session.IsArchived, &archiveReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found: %s", id)
		}
		return nil, err
	}

	if archiveReason.Valid {
		session.ArchiveReason = SessionArchiveReason(archiveReason.String)
	}

	if err := json.Unmarshal(transcriptJSON, &session.Transcript); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal transcript, using empty")
		session.Transcript = Transcript{}
	}

	if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal metadata, using empty")
		session.Metadata = make(map[string]interface{})
	}

	return &session, nil
}

func (s *SQLiteSessionStore) GetByKey(key SessionKey) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var session Session
	var transcriptJSON, metadataJSON []byte
	var archiveReason sql.NullString

	err := s.db.QueryRow(`
		SELECT id, key, label, session_file, agent_id,
		       created_at, modified_at, last_accessed,
		       transcript_json, metadata_json, is_archived, archive_reason
		FROM sessions WHERE key = ?
	`, string(key)).Scan(
		&session.ID, &session.Key, &session.Label,
		&session.SessionFile, &session.AgentID,
		&session.CreatedAt, &session.ModifiedAt, &session.LastAccessed,
		&transcriptJSON, &metadataJSON, &session.IsArchived, &archiveReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found by key: %s", key)
		}
		return nil, err
	}

	if archiveReason.Valid {
		session.ArchiveReason = SessionArchiveReason(archiveReason.String)
	}

	if err := json.Unmarshal(transcriptJSON, &session.Transcript); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal transcript, using empty")
		session.Transcript = Transcript{}
	}

	if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal metadata, using empty")
		session.Metadata = make(map[string]interface{})
	}

	return &session, nil
}

func (s *SQLiteSessionStore) GetByFile(sessionFile string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var session Session
	var transcriptJSON, metadataJSON []byte
	var archiveReason sql.NullString

	err := s.db.QueryRow(`
		SELECT id, key, label, session_file, agent_id,
		       created_at, modified_at, last_accessed,
		       transcript_json, metadata_json, is_archived, archive_reason
		FROM sessions WHERE session_file = ?
	`, sessionFile).Scan(
		&session.ID, &session.Key, &session.Label,
		&session.SessionFile, &session.AgentID,
		&session.CreatedAt, &session.ModifiedAt, &session.LastAccessed,
		&transcriptJSON, &metadataJSON, &session.IsArchived, &archiveReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found by file: %s", sessionFile)
		}
		return nil, err
	}

	if archiveReason.Valid {
		session.ArchiveReason = SessionArchiveReason(archiveReason.String)
	}

	if err := json.Unmarshal(transcriptJSON, &session.Transcript); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal transcript, using empty")
		session.Transcript = Transcript{}
	}

	if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
		log.Warn().Err(err).Msg("Failed to unmarshal metadata, using empty")
		session.Metadata = make(map[string]interface{})
	}

	return &session, nil
}

func (s *SQLiteSessionStore) Update(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	transcriptJSON, err := json.Marshal(session.Transcript)
	if err != nil {
		return err
	}

	metadataJSON, err := json.Marshal(session.Metadata)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		UPDATE sessions SET
			key = ?,
			label = ?,
			session_file = ?,
			agent_id = ?,
			modified_at = ?,
			last_accessed = ?,
			transcript_json = ?,
			metadata_json = ?,
			is_archived = ?,
			archive_reason = ?
		WHERE id = ?
	`, string(session.Key), string(session.Label),
		session.SessionFile, session.AgentID,
		session.ModifiedAt, session.LastAccessed,
		transcriptJSON, metadataJSON,
		session.IsArchived, string(session.ArchiveReason),
		string(session.ID))

	return err
}

func (s *SQLiteSessionStore) Delete(id SessionID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`DELETE FROM sessions WHERE id = ?`, string(id))
	return err
}

func (s *SQLiteSessionStore) List() ([]*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`
		SELECT id, key, label, session_file, agent_id,
		       created_at, modified_at, last_accessed,
		       transcript_json, metadata_json, is_archived, archive_reason
		FROM sessions ORDER BY modified_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*Session
	for rows.Next() {
		var session Session
		var transcriptJSON, metadataJSON []byte
		var archiveReason sql.NullString

		if err := rows.Scan(
			&session.ID, &session.Key, &session.Label,
			&session.SessionFile, &session.AgentID,
			&session.CreatedAt, &session.ModifiedAt, &session.LastAccessed,
			&transcriptJSON, &metadataJSON,
			&session.IsArchived, &archiveReason,
		); err != nil {
			continue
		}

		if archiveReason.Valid {
			session.ArchiveReason = SessionArchiveReason(archiveReason.String)
		}

		if err := json.Unmarshal(transcriptJSON, &session.Transcript); err != nil {
			session.Transcript = Transcript{}
		}

		if err := json.Unmarshal(metadataJSON, &session.Metadata); err != nil {
			session.Metadata = make(map[string]interface{})
		}

		sessions = append(sessions, &session)
	}

	return sessions, nil
}

func (s *SQLiteSessionStore) Exists(id SessionID) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(1) FROM sessions WHERE id = ?
	`, string(id)).Scan(&count)

	return count > 0, err
}

func (s *SQLiteSessionStore) ExistsByKey(key SessionKey) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(1) FROM sessions WHERE key = ?
	`, string(key)).Scan(&count)

	return count > 0, err
}

func (s *SQLiteSessionStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteSessionStore) Prune(olderThan time.Duration, maxSessions int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-olderThan)
	
	_, err := s.db.Exec(`
		DELETE FROM sessions 
		WHERE last_accessed < ?
	`, cutoff)
	if err != nil {
		return err
	}

	if maxSessions > 0 {
		_, err = s.db.Exec(`
			DELETE FROM sessions 
			WHERE id NOT IN (
				SELECT id FROM sessions ORDER BY last_accessed DESC LIMIT ?
			)
		`, maxSessions)
	}

	return err
}

func DefaultSessionDBPath(baseDir string) string {
	return filepath.Join(baseDir, "sessions.db")
}
