package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type CodingAgentCloudFlare struct {
	WorkerURL  string
	HTTPClient *http.Client
}

type CodingAgentCloudFlareSession struct {
	WorkerURL     string
	SessionID     string
	RepositoryURL string
	History       []AgentMessage
	HTTPClient    *http.Client
}

func NewCodingAgentCloudFlare(url string) *CodingAgentCloudFlare {
	return &CodingAgentCloudFlare{
		WorkerURL: url,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *CodingAgentCloudFlare) StartSession(sessionID string, repositoryURL string) (AgentSession, error) {
	session := &CodingAgentCloudFlareSession{
		WorkerURL:     c.WorkerURL,
		SessionID:     sessionID,
		RepositoryURL: repositoryURL,
		History:       []AgentMessage{},
		HTTPClient:    c.HTTPClient,
	}

	err := session.setRepositoryForSession()
	if err != nil {
		return nil, err
	}

	err = session.UpdateHistory()
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (c *CodingAgentCloudFlare) GetSession(sessionID string) (AgentSession, error) {
	session := &CodingAgentCloudFlareSession{
		WorkerURL:  c.WorkerURL,
		SessionID:  sessionID,
		History:    []AgentMessage{},
		HTTPClient: c.HTTPClient,
	}

	err := session.UpdateHistory()
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (s *CodingAgentCloudFlareSession) SendMessage(message string) (string, error) {
	// Create JSON request body
	requestBody := map[string]string{
		"message": message,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %v", err)
	}

	// send message to Cloudflare Worker and update history
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/agent/chat?sessionId=%s&repository=%s", s.WorkerURL, s.SessionID, s.RepositoryURL), bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to send message, status code: %d", resp.StatusCode)
	}

	err = s.UpdateHistory()
	if err != nil {
		return "", err
	}

	messageResponse, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	response := string(messageResponse)
	return response, nil
}

func (s *CodingAgentCloudFlareSession) UpdateHistory() error {
	// fetch message history from Cloudflare Worker
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/agent/history?sessionId=%s", s.WorkerURL, s.SessionID), nil)
	if err != nil {
		return err
	}

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch history, status code: %d", resp.StatusCode)
	}

	historyResponse, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var messages []AgentMessage
	err = json.Unmarshal(historyResponse, &messages)
	if err != nil {
		return err
	}
	s.History = messages
	return nil
}

func (s *CodingAgentCloudFlareSession) setRepositoryForSession() error {
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/agent/setRepository?sessionId=%s&repository=%s", s.WorkerURL, s.SessionID, s.RepositoryURL), nil)
	if err != nil {
		return err
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to set repository, status code: %d", resp.StatusCode)
	}
	return nil
}

func (s *CodingAgentCloudFlareSession) GetHistory() []AgentMessage {
	return s.History
}
