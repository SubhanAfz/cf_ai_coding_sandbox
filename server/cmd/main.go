package main

import (
	"net/http"

	"github.com/SubhanAfz/cf_ai_coding_sandbox/server/pkg/agent"
	"github.com/SubhanAfz/cf_ai_coding_sandbox/server/pkg/server"
)

func main() {
	agent := agent.NewCodingAgentCloudFlare("http://localhost:8787")
	server := server.NewRESTServer(agent)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /session/start", server.StartSessionHandler)
	mux.HandleFunc("GET /session/history", server.GetSessionHistoryHandler)
	mux.HandleFunc("POST /session/message", server.SendMessageHandler)

	http.ListenAndServe(":8080", mux)
}
