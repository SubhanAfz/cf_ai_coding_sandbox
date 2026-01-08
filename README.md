# Chat about a Git Repository
This TUI application allows an AI agent to search through a cloned git repository using bash.
You can ask questions to the AI Agent and it can execute bash commands in a Cloudflare Sandbox until it determines it has enough information to answer your request.


# How to run TUI application
Install Go 1.25.5 and run:
```bash
cd tui
make run
```
You can also compile it by running 
```bash
cd tui
make build
```
The compiled binary should live in the bin/ directory

## Cloudflare features used:
- Cloudflare Workers
- Cloudflare Durable Objects
- Cloudflare Agents
- Cloudflare Sandbox