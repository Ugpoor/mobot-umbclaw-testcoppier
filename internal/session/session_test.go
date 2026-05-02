package session

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSession(t *testing.T) {
	session := &Session{
		ID:           SessionID("session-1"),
		Key:          SessionKey("my-session-key"),
		Label:        SessionLabel("Test Session"),
		CreatedAt:    time.Now(),
		ModifiedAt:   time.Now(),
		LastAccessed: time.Now(),
		Transcript: Transcript{
			Messages: []Message{
				{
					ID:        "msg-1",
					Role:      MessageRoleUser,
					Content:   "Hello",
					Timestamp: time.Now(),
				},
			},
		},
		Metadata: map[string]interface{}{
			"user": "test-user",
		},
	}

	assert.Equal(t, SessionID("session-1"), session.ID)
	assert.Equal(t, SessionKey("my-session-key"), session.Key)
	assert.Equal(t, SessionLabel("Test Session"), session.Label)
	assert.Equal(t, 1, len(session.Transcript.Messages))
}

func TestMessage(t *testing.T) {
	msg := Message{
		ID:        "msg-1",
		Role:      MessageRoleAssistant,
		Content:   "Hello, how can I help you?",
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"model": "gpt-4",
		},
	}

	assert.Equal(t, "msg-1", msg.ID)
	assert.Equal(t, MessageRoleAssistant, msg.Role)
	assert.Equal(t, "Hello, how can I help you?", msg.Content)
}

func TestSessionManager(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "session-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	dbPath := tempDir + "/sessions.db"
	store, err := NewSQLiteSessionStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	mgr := NewSessionManager(store)

	t.Run("Create Session", func(t *testing.T) {
		session := &Session{
			Key:   SessionKey("test-key-1"),
			Label: SessionLabel("Test Session"),
		}

		err := mgr.Create(session)
		require.NoError(t, err)
		assert.NotEmpty(t, session.ID)
		assert.False(t, session.CreatedAt.IsZero())
		assert.False(t, session.ModifiedAt.IsZero())
		assert.False(t, session.LastAccessed.IsZero())
	})

	t.Run("Get Session by ID", func(t *testing.T) {
		// Create a session first
		session := &Session{
			Key:   SessionKey("test-key-2"),
			Label: SessionLabel("Test Session 2"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Get by ID
		retrieved, err := mgr.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, session.ID, retrieved.ID)
		assert.Equal(t, session.Key, retrieved.Key)
	})

	t.Run("Get Session by Key", func(t *testing.T) {
		// Create a session
		session := &Session{
			Key:   SessionKey("test-key-3"),
			Label: SessionLabel("Test Session 3"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Get by key
		retrieved, err := mgr.GetByKey(SessionKey("test-key-3"))
		require.NoError(t, err)
		assert.Equal(t, session.ID, retrieved.ID)
	})

	t.Run("Update Session", func(t *testing.T) {
		// Create a session
		session := &Session{
			Key:   SessionKey("test-key-4"),
			Label: SessionLabel("Original Label"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		originalModified := session.ModifiedAt

		// Update
		session.Label = SessionLabel("Updated Label")
		time.Sleep(10 * time.Millisecond) // Ensure time difference
		err = mgr.Update(session)
		require.NoError(t, err)

		// Verify
		retrieved, err := mgr.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, SessionLabel("Updated Label"), retrieved.Label)
		assert.True(t, retrieved.ModifiedAt.After(originalModified))
	})

	t.Run("Delete Session", func(t *testing.T) {
		// Create a session
		session := &Session{
			Key:   SessionKey("test-key-5"),
			Label: SessionLabel("To Delete"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Delete
		err = mgr.Delete(session.ID)
		require.NoError(t, err)

		// Verify deleted
		_, err = mgr.Get(session.ID)
		assert.Error(t, err)
	})

	t.Run("List Sessions", func(t *testing.T) {
		// Create multiple sessions
		for i := 0; i < 3; i++ {
			session := &Session{
				Key:   SessionKey("list-key-" + string(rune('a'+i))),
				Label: SessionLabel("List Session"),
			}
			err := mgr.Create(session)
			require.NoError(t, err)
		}

		sessions, err := mgr.List()
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(sessions), 3)
	})

	t.Run("Exists", func(t *testing.T) {
		// Create a session
		session := &Session{
			Key:   SessionKey("exists-key"),
			Label: SessionLabel("Exists Test"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Check exists by ID
		exists, err := mgr.Exists(session.ID)
		require.NoError(t, err)
		assert.True(t, exists)

		// Check exists by key
		existsByKey, err := mgr.ExistsByKey(session.Key)
		require.NoError(t, err)
		assert.True(t, existsByKey)

		// Check non-existent
		exists, err = mgr.Exists(SessionID("non-existent"))
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestSessionManagerMessages(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "session-msg-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	dbPath := tempDir + "/sessions.db"
	store, err := NewSQLiteSessionStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	mgr := NewSessionManager(store)

	// Create a session
	session := &Session{
		Key:   SessionKey("msg-test-key"),
		Label: SessionLabel("Message Test"),
	}
	err = mgr.Create(session)
	require.NoError(t, err)

	t.Run("Add Message", func(t *testing.T) {
		msg := Message{
			Role:    MessageRoleUser,
			Content: "Hello, assistant!",
		}

		err := mgr.AddMessage(session.ID, msg)
		require.NoError(t, err)

		// Verify
		retrieved, err := mgr.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, len(retrieved.Transcript.Messages))
		assert.Equal(t, "Hello, assistant!", retrieved.Transcript.Messages[0].Content)
	})

	t.Run("Add Multiple Messages", func(t *testing.T) {
		// Add assistant response
		msg1 := Message{
			Role:    MessageRoleAssistant,
			Content: "Hello! How can I help you?",
		}
		err := mgr.AddMessage(session.ID, msg1)
		require.NoError(t, err)

		// Add user follow-up
		msg2 := Message{
			Role:    MessageRoleUser,
			Content: "Tell me about mobot",
		}
		err = mgr.AddMessage(session.ID, msg2)
		require.NoError(t, err)

		// Verify
		retrieved, err := mgr.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, 3, len(retrieved.Transcript.Messages))
	})

	t.Run("Get Transcript", func(t *testing.T) {
		transcript, err := mgr.GetTranscript(session.ID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(transcript.Messages), 3)
	})
}

func TestSessionLifecycleEvents(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "session-event-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	dbPath := tempDir + "/sessions.db"
	store, err := NewSQLiteSessionStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	mgr := NewSessionManager(store)

	// Track events
	events := make([]string, 0)
	mgr.RegisterHandler(func(event SessionLifecycleEvent, session *Session) {
		events = append(events, string(event))
	})

	t.Run("Create Event", func(t *testing.T) {
		session := &Session{
			Key:   SessionKey("event-test-1"),
			Label: SessionLabel("Event Test"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Wait for event
		time.Sleep(50 * time.Millisecond)
		assert.Contains(t, events, "session_created")
	})

	t.Run("Access Event", func(t *testing.T) {
		session := &Session{
			Key:   SessionKey("event-test-2"),
			Label: SessionLabel("Event Test 2"),
		}
		err := mgr.Create(session)
		require.NoError(t, err)

		// Clear previous events
		events = []string{}

		// Access session
		_, err = mgr.Get(session.ID)
		require.NoError(t, err)

		// Wait for event
		time.Sleep(50 * time.Millisecond)
		assert.Contains(t, events, "session_accessed")
	})
}

func TestSQLiteSessionStorePrune(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "session-prune-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	dbPath := tempDir + "/sessions.db"
	store, err := NewSQLiteSessionStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	// Create old sessions
	for i := 0; i < 5; i++ {
		session := &Session{
			ID:           SessionID("old-session-" + string(rune('a'+i))),
			Key:          SessionKey("old-key-" + string(rune('a'+i))),
			Label:        SessionLabel("Old Session"),
			CreatedAt:    time.Now().Add(-48 * time.Hour),
			ModifiedAt:   time.Now().Add(-48 * time.Hour),
			LastAccessed: time.Now().Add(-48 * time.Hour),
		}
		err := store.Create(session)
		require.NoError(t, err)
	}

	// Create recent sessions
	for i := 0; i < 3; i++ {
		session := &Session{
			ID:           SessionID("recent-session-" + string(rune('a'+i))),
			Key:          SessionKey("recent-key-" + string(rune('a'+i))),
			Label:        SessionLabel("Recent Session"),
			CreatedAt:    time.Now(),
			ModifiedAt:   time.Now(),
			LastAccessed: time.Now(),
		}
		err := store.Create(session)
		require.NoError(t, err)
	}

	// Prune sessions older than 24 hours
	err = store.Prune(24*time.Hour, 0)
	require.NoError(t, err)

	// Verify old sessions are deleted
	for i := 0; i < 5; i++ {
		exists, _ := store.Exists(SessionID("old-session-" + string(rune('a'+i))))
		assert.False(t, exists)
	}

	// Verify recent sessions still exist
	for i := 0; i < 3; i++ {
		exists, _ := store.Exists(SessionID("recent-session-" + string(rune('a'+i))))
		assert.True(t, exists)
	}
}

func TestDefaultSessionDBPath(t *testing.T) {
	path := DefaultSessionDBPath("/tmp/test")
	assert.Equal(t, "/tmp/test/sessions.db", path)
}
