package server

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SubhanAfz/cf_ai_coding_sandbox/server/pkg/agent"
	"github.com/SubhanAfz/cf_ai_coding_sandbox/server/pkg/session"
)

type RESTServer struct {
	Agent agent.Agent
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJsonError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
}

func NewRESTServer(agent agent.Agent) *RESTServer {
	return &RESTServer{
		Agent: agent,
	}
}

func (s *RESTServer) GetAgent() agent.Agent {
	return s.Agent
}

type StartSessionResponse struct {
	Success bool   `json:"success"`
	Session string `json:"session_id"`
}

func (s *RESTServer) StartSessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJsonError(w, http.StatusMethodNotAllowed, http.ErrNotSupported)
		return
	}
	repositoryURL := r.URL.Query().Get("repository")

	if repositoryURL == "" {
		writeJsonError(w, http.StatusBadRequest, http.ErrMissingFile)
		return
	}

	sessionID := session.GenerateSessionID()
	_, err := s.Agent.StartSession(sessionID, repositoryURL)

	if err != nil {
		writeJsonError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StartSessionResponse{Success: true, Session: sessionID})
}

type GetSessionHistoryResponse struct {
	History []agent.AgentMessage `json:"history"`
}

func (s *RESTServer) GetSessionHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJsonError(w, http.StatusMethodNotAllowed, http.ErrNotSupported)
		return
	}
	sessionID := r.URL.Query().Get("session_id")
	session, err := s.Agent.GetSession(sessionID)
	if err != nil {
		writeJsonError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetSessionHistoryResponse{History: session.GetHistory()})
}

type SendMessageRequest struct {
	Message string `json:"message"`
}

type SendMessageResponse struct {
	Response string `json:"response"`
}

func (s *RESTServer) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJsonError(w, http.StatusMethodNotAllowed, http.ErrNotSupported)
		return
	}
	sessionID := r.URL.Query().Get("session_id")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJsonError(w, http.StatusBadRequest, err)
		return
	}

	var sendMessageRequest SendMessageRequest
	err = json.Unmarshal(body, &sendMessageRequest)
	if err != nil {
		writeJsonError(w, http.StatusBadRequest, err)
		return
	}

	message := sendMessageRequest.Message

	session, err := s.Agent.GetSession(sessionID)
	if err != nil {
		writeJsonError(w, http.StatusInternalServerError, err)
		return
	}

	responseMessage, err := session.SendMessage(message)
	if err != nil {
		writeJsonError(w, http.StatusInternalServerError, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SendMessageResponse{Response: responseMessage})
}
