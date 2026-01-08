package agent

type AgentMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Agent interface {
	StartSession(sessionID string, repositoryURL string) (AgentSession, error)
	GetSession(sessionID string) (AgentSession, error)
}

type AgentSession interface {
	SendMessage(message string) (string, error)
	UpdateHistory() error
	GetHistory() []AgentMessage
}
