package main

import (
	"github.com/SubhanAfz/cf_ai_coding_sandbox/server/pkg/agent"
)

func main() {
	agent := agent.NewCodingAgentCloudFlare("http://localhost:8787")
}
