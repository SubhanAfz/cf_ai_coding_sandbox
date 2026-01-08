package session

import (
	"bufio"
	"os"
	"strings"

	"github.com/google/uuid"
)

const SessionsFile = "sessions.txt"

// GenerateSessionID creates a new unique session ID without hyphens
func GenerateSessionID() string {
	return strings.ReplaceAll(uuid.New().String(), "-", "")
}

// LoadSessions reads all session IDs from sessions.txt
func LoadSessions() ([]string, error) {
	file, err := os.Open(SessionsFile)
	if os.IsNotExist(err) {
		return []string{}, nil // No sessions yet
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var sessions []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if line := scanner.Text(); line != "" {
			sessions = append(sessions, line)
		}
	}
	return sessions, scanner.Err()
}

// SaveSession appends a new session ID to sessions.txt
func SaveSession(sessionID string) error {
	file, err := os.OpenFile(SessionsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(sessionID + "\n")
	return err
}
