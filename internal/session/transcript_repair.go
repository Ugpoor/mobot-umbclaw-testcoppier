package session

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type TranscriptRepairResult struct {
	SourcePath     string
	ArchivedPath   string
	RepairedPath   string
	TotalMessages  int
	RepairedCount  int
	FailedCount    int
	Success        bool
	Error          error
}

type TranscriptRepairer struct {
	fileStore *TranscriptFileStore
}

func NewTranscriptRepairer(fileStore *TranscriptFileStore) *TranscriptRepairer {
	return &TranscriptRepairer{
		fileStore: fileStore,
	}
}

func (r *TranscriptRepairer) RepairTranscript(filePath string) *TranscriptRepairResult {
	result := &TranscriptRepairResult{
		SourcePath: filePath,
	}

	file, err := os.Open(filePath)
	if err != nil {
		result.Error = fmt.Errorf("failed to open file: %w", err)
		return result
	}
	defer file.Close()

	var repairedMessages []Message
	scanner := bufio.NewScanner(file)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		
		if line == "" {
			continue
		}

		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			result.FailedCount++
			continue
		}

		if repaired, ok := r.repairMessage(&msg); ok {
			repairedMessages = append(repairedMessages, repaired)
			result.RepairedCount++
		} else {
			repairedMessages = append(repairedMessages, msg)
		}
		result.TotalMessages++
	}

	if err := scanner.Err(); err != nil {
		result.Error = fmt.Errorf("scanner error: %w", err)
		return result
	}

	archivedPath, err := r.fileStore.ArchiveFileOnDisk(filePath, SessionArchiveRepaired)
	if err != nil {
		result.Error = fmt.Errorf("failed to archive: %w", err)
		return result
	}
	result.ArchivedPath = archivedPath

	newTranscript := Transcript{Messages: repairedMessages}
	if err := r.fileStore.SaveTranscript(filePath, newTranscript); err != nil {
		result.Error = fmt.Errorf("failed to save repaired: %w", err)
		return result
	}
	result.RepairedPath = filePath

	result.Success = true
	return result
}

func (r *TranscriptRepairer) repairMessage(msg *Message) (Message, bool) {
	repaired := false

	if msg.ID == "" {
		msg.ID = generateID()
		repaired = true
	}

	if msg.Timestamp.IsZero() {
		msg.Timestamp = msg.CreatedAt
		if msg.Timestamp.IsZero() {
			msg.Timestamp = time.Now()
		}
		repaired = true
	}

	if msg.Metadata == nil {
		msg.Metadata = make(map[string]interface{})
		repaired = true
	}

	return *msg, repaired
}

func (r *TranscriptRepairer) BatchRepairTranscripts(dirPath string) ([]*TranscriptRepairResult, error) {
	var results []*TranscriptRepairResult

	files, err := filepath.Glob(filepath.Join(dirPath, "*.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	for _, file := range files {
		result := r.RepairTranscript(file)
		results = append(results, result)
	}

	return results, nil
}

type TranscriptMigrator struct {
	fileStore *TranscriptFileStore
	sessionStore SessionStore
}

func NewTranscriptMigrator(fileStore *TranscriptFileStore, sessionStore SessionStore) *TranscriptMigrator {
	return &TranscriptMigrator{
		fileStore:    fileStore,
		sessionStore: sessionStore,
	}
}

func (m *TranscriptMigrator) ImportTranscriptFromFile(sessionID SessionID, filePath string) error {
	transcript, err := m.fileStore.LoadTranscript(filePath)
	if err != nil {
		return fmt.Errorf("failed to load transcript: %w", err)
	}

	session, err := m.sessionStore.Get(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	session.Transcript = *transcript
	session.SessionFile = filePath

	if err := m.sessionStore.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

func (m *TranscriptMigrator) ExportTranscriptToFile(sessionID SessionID, filePath string) error {
	session, err := m.sessionStore.Get(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if err := m.fileStore.SaveTranscript(filePath, session.Transcript); err != nil {
		return fmt.Errorf("failed to save transcript: %w", err)
	}

	session.SessionFile = filePath
	if err := m.sessionStore.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

func (m *TranscriptMigrator) MigrateTranscriptFromSQLiteToFile(sessionID SessionID, agentID string) error {
	session, err := m.sessionStore.Get(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	filePath := m.fileStore.ResolveTranscriptPath(sessionID, agentID)
	if err := m.fileStore.SaveTranscript(filePath, session.Transcript); err != nil {
		return fmt.Errorf("failed to save transcript: %w", err)
	}

	session.SessionFile = filePath
	if err := m.sessionStore.Update(session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}
