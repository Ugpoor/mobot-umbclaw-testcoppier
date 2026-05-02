package session

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var looksLikeGeneratedSessionIDRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func looksLikeGeneratedSessionID(value string) bool {
	return looksLikeGeneratedSessionIDRegex.MatchString(value)
}

type TranscriptFileStore struct {
	sessionsDir string
}

func NewTranscriptFileStore(sessionsDir string) *TranscriptFileStore {
	_ = os.MkdirAll(sessionsDir, 0755)
	return &TranscriptFileStore{
		sessionsDir: sessionsDir,
	}
}

func (fs *TranscriptFileStore) ResolveTranscriptPath(sessionID SessionID, agentID string) string {
	if agentID != "" {
		return filepath.Join(fs.sessionsDir, agentID, fmt.Sprintf("%s.jsonl", sessionID))
	}
	return filepath.Join(fs.sessionsDir, fmt.Sprintf("%s.jsonl", sessionID))
}

func (fs *TranscriptFileStore) ResolveTranscriptPathInDir(sessionID SessionID, dir string) string {
	return filepath.Join(dir, fmt.Sprintf("%s.jsonl", sessionID))
}

func (fs *TranscriptFileStore) ResolveSessionFilePath(sessionID SessionID, sessionFile string, agentID string) string {
	if sessionFile != "" {
		if filepath.IsAbs(sessionFile) {
			return sessionFile
		}
		if agentID != "" {
			return filepath.Join(fs.sessionsDir, agentID, sessionFile)
		}
		return filepath.Join(fs.sessionsDir, sessionFile)
	}
	return fs.ResolveTranscriptPath(sessionID, agentID)
}

func (fs *TranscriptFileStore) ExtractGeneratedTranscriptSessionID(fileName string) string {
	trimmed := strings.TrimSpace(fileName)
	if trimmed == "" {
		return ""
	}
	
	base := filepath.Base(trimmed)
	if !strings.HasSuffix(base, ".jsonl") {
		return ""
	}
	
	withoutExt := base[:len(base)-len(".jsonl")]
	
	if idx := strings.Index(withoutExt, "-topic-"); idx > 0 {
		topicSessionID := withoutExt[:idx]
		if looksLikeGeneratedSessionID(topicSessionID) {
			return topicSessionID
		}
		return ""
	}
	
	if looksLikeGeneratedSessionID(withoutExt) {
		return withoutExt
	}
	
	return ""
}

func (fs *TranscriptFileStore) ClassifyTranscriptCandidate(sessionID SessionID, sessionFile string) string {
	transcriptSessionID := fs.ExtractGeneratedTranscriptSessionID(sessionFile)
	if transcriptSessionID == "" {
		return "custom"
	}
	if transcriptSessionID == string(sessionID) {
		return "current"
	}
	return "stale"
}

func (fs *TranscriptFileStore) ResolveTranscriptCandidates(sessionID SessionID, storePath string, sessionFile string, agentID string) []string {
	var candidates []string
	
	pushCandidate := func(resolve func() string) {
		defer func() {
			if r := recover(); r != nil {
			}
		}()
		
		if path := resolve(); path != "" {
			candidates = append(candidates, path)
		}
	}
	
	sessionFileState := fs.ClassifyTranscriptCandidate(sessionID, sessionFile)
	
	if storePath != "" {
		sessionsDir := filepath.Dir(storePath)
		if sessionFile != "" && sessionFileState != "stale" {
			pushCandidate(func() string {
				return fs.ResolveSessionFilePath(sessionID, sessionFile, agentID)
			})
		}
		pushCandidate(func() string {
			return fs.ResolveTranscriptPathInDir(sessionID, sessionsDir)
		})
		if sessionFile != "" && sessionFileState == "stale" {
			pushCandidate(func() string {
				return fs.ResolveSessionFilePath(sessionID, sessionFile, agentID)
			})
		}
	} else if sessionFile != "" {
		if agentID != "" {
			if sessionFileState != "stale" {
				pushCandidate(func() string {
					return fs.ResolveSessionFilePath(sessionID, sessionFile, agentID)
				})
			}
		} else {
			trimmed := strings.TrimSpace(sessionFile)
			if trimmed != "" {
				if absPath, err := filepath.Abs(trimmed); err == nil {
					candidates = append(candidates, absPath)
				}
			}
		}
	}
	
	if agentID != "" {
		pushCandidate(func() string {
			return fs.ResolveTranscriptPath(sessionID, agentID)
		})
		if sessionFile != "" && sessionFileState == "stale" {
			pushCandidate(func() string {
				return fs.ResolveSessionFilePath(sessionID, sessionFile, agentID)
			})
		}
	}
	
	return uniqueStrings(candidates)
}

func (fs *TranscriptFileStore) FormatArchiveTimestamp() string {
	return time.Now().Format("20060102150405")
}

func (fs *TranscriptFileStore) ArchiveFileOnDisk(filePath string, reason SessionArchiveReason) (string, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file not found: %s", filePath)
	}
	
	ts := fs.FormatArchiveTimestamp()
	archivedPath := fmt.Sprintf("%s.%s.%s", filePath, reason, ts)
	
	if err := os.Rename(filePath, archivedPath); err != nil {
		return "", err
	}
	
	return archivedPath, nil
}

func (fs *TranscriptFileStore) ArchiveSessionTranscripts(sessionID SessionID, storePath string, sessionFile string, agentID string, reason SessionArchiveReason, restrictToStoreDir bool) ([]ArchivedSessionTranscript, error) {
	candidates := fs.ResolveTranscriptCandidates(sessionID, storePath, sessionFile, agentID)
	
	var archived []ArchivedSessionTranscript
	
	for _, path := range candidates {
		if restrictToStoreDir {
			if !strings.HasPrefix(filepath.Clean(path), filepath.Clean(fs.sessionsDir)) {
				continue
			}
		}
		
		if archivedPath, err := fs.ArchiveFileOnDisk(path, reason); err == nil {
			archived = append(archived, ArchivedSessionTranscript{
				SourcePath:   path,
				ArchivedPath: archivedPath,
			})
		}
	}
	
	return archived, nil
}

func (fs *TranscriptFileStore) SaveTranscript(filePath string, transcript Transcript) error {
	_ = os.MkdirAll(filepath.Dir(filePath), 0755)
	
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := bufio.NewWriter(file)
	for _, msg := range transcript.Messages {
		data, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		if _, err := writer.Write(data); err != nil {
			return err
		}
		if _, err := writer.WriteString("\n"); err != nil {
			return err
		}
	}
	
	return writer.Flush()
}

func (fs *TranscriptFileStore) LoadTranscript(filePath string) (*Transcript, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var transcript Transcript
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		transcript.Messages = append(transcript.Messages, msg)
	}
	
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	
	return &transcript, nil
}

func (fs *TranscriptFileStore) AppendMessage(filePath string, message Message) error {
	_ = os.MkdirAll(filepath.Dir(filePath), 0755)
	
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	
	if _, err := file.Write(data); err != nil {
		return err
	}
	if _, err := file.WriteString("\n"); err != nil {
		return err
	}
	
	return nil
}

func (fs *TranscriptFileStore) FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil
}

func uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
