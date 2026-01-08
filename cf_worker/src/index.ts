import { getSandbox, Sandbox } from "@cloudflare/sandbox";
import { Agent, AgentNamespace, getAgentByName } from "agents";
import OpenAI from "openai";

export { Sandbox } from "@cloudflare/sandbox";

interface Env {
  CodingAgent: AgentNamespace<CodingAgent>;
  Sandbox: DurableObjectNamespace<Sandbox>;
  OPENAI_API_KEY: string;
}

interface AgentMessage { 
  role: 'user' | 'assistant' | 'system';
  content: string;
}

interface CodingAgentState {
  messages: AgentMessage[];
  repoReady: boolean;
  repoURL: string;
  sessionId: string;
}

export default {
  async fetch(request: Request, env: Env, ctx: ExecutionContext): Promise<Response> {
    const url = new URL(request.url);
    
    const sessionId = url.searchParams.get('sessionId') || 'default-session';
    const repository = url.searchParams.get('repository') || 'https://github.com/SubhanAfz/cf_ai_coding_sandbox';

    if (url.pathname.startsWith('/agent')) {
      const agent = await getAgentByName<Env, CodingAgent>(env.CodingAgent, sessionId);
      const headers = new Headers(request.headers);
      headers.set('X-Session-ID', sessionId);
      headers.set('X-Repository', repository);
      return agent.fetch(
        new Request(request.url, {
          method: request.method,
          headers: headers,
          body: request.body,
        }),
      )
    } 
    return new Response('Not Found', { status: 404 });
  },
} satisfies ExportedHandler<Env>;

export class CodingAgent extends Agent<Env, CodingAgentState> {
  private client: OpenAI;
  private readonly systemPrompt = `You are a helpful AI coding assistant with bash command execution capabilities. 
  You are knowledgeable about programming, software development, and can help with debugging, code review, and technical questions. 
  You have access to a secure sandbox environment where you can execute bash commands to help users analyze code, run scripts, check file contents, and perform various development tasks. 
  Always provide clear, concise, and practical advice. 
  When appropriate, use the execute_bash_command function to run commands that would help answer the user's questions.
  If a repository has been provided, you can navigate to it in /workspace/repo and explore its contents as needed.
  `;

  override initialState: CodingAgentState = {
    messages: [],
    repoReady: false,
    repoURL: '',
    sessionId: '',
  };

  constructor(state: DurableObjectState, env: Env) {
    super(state, env);
    this.client = new OpenAI({
      apiKey: env.OPENAI_API_KEY,
    });
  }

  override async onRequest(request: Request): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname === '/agent/chat' && request.method === 'POST') {
      // Set session ID if not already set
      if (!this.state.sessionId) {
        this.state.sessionId = url.searchParams.get('sessionId') || 'default-session';
      }
      const repoURL = request.headers.get('X-Repository');
      if (repoURL && this.state.repoReady === false) {
        this.state.repoURL = repoURL;
        try {
          await this.setupRepository(this.state.sessionId);
        } catch (error) {
          return new Response('Failed to set up repository', { status: 500 });
        } 
      }
      
      const body = await request.json() as { message: string };
      const response = await this.handleChatMessage(body.message);
      return response;

    } else if (url.pathname === "/agent/history" && request.method === "GET") {
      return new Response(JSON.stringify(this.state.messages), {
        headers: { 'Content-Type': 'application/json' },
      });
    } else if (url.pathname === "/agent/setRepository" && request.method === "POST") {
      // Set session ID if not already set
      if (!this.state.sessionId) {
        this.state.sessionId = request.headers.get('X-Session-ID') || 'default-session';
      }
      
      const repoURL = request.headers.get('X-Repository');
      if (repoURL) {
        this.state.repoURL = repoURL;
      } else {
        return new Response('Repository URL not provided', { status: 400 });
      }
      
      try {
        await this.setupRepository(this.state.sessionId);
        return new Response('Repository set up successfully', { status: 200 });
      } catch (error) {
        return new Response('Failed to set up repository', { status: 500 });
      }
    }
    
    return new Response('Not Found', { status: 404 });
  }

  private async executeBashCommand(command: string): Promise<{
    success: boolean;
    output: string;
    error: string;
    exitCode: number;
  }>{
    const sandboxId = `sandbox${this.state.sessionId}`;
    
    try {
      const sandbox = getSandbox(this.env.Sandbox, sandboxId);

      const result = await sandbox.exec(command, {
        timeout: 30000,
        onOutput: (stream, data) => {
          console.log(`[${stream}] ${data}`);
        }
      });
      // truncate output to avoid excessive length
      const maxLength = 4096;
      let output = result.stdout || '';
      let error = result.stderr || '';
      
      if (output.length > maxLength) {
        output = output.substring(0, maxLength) + '\n... (output truncated)';
      }
      
      if (error.length > maxLength) {
        error = error.substring(0, maxLength) + '\n... (error truncated)';
      }

      return {
        success: result.success,
        output,
        error,
        exitCode: result.exitCode || 0
      };
    } catch (error) {
      console.error('Error executing bash command:', error);
      return {
        success: false,
        output: '',
        error: `Failed to execute command: ${error}`,
        exitCode: 1
      };
    }
  }

  private async setupRepository(sessionID: string): Promise<void> {
    const sandboxId = `sandbox${sessionID}`;
    try {
      const sandbox = getSandbox(this.env.Sandbox, sandboxId);
      await sandbox.exec(`git clone ${this.state.repoURL} /workspace/repo`);
      this.state.repoReady = true;
    } catch (error) {
      console.error('Error getting sandbox:', error);
      throw error;
    }
  }

  private async retryOpenAICall<T>(
    callFn: () => Promise<T>,
    maxRetries: number = 3,
    baseDelay: number = 1000
  ): Promise<T> {
    let lastError: Error;
    
    for (let attempt = 1; attempt <= maxRetries; attempt++) {
      try {
        return await callFn();
      } catch (error) {
        lastError = error as Error;
        console.log(`OpenAI call attempt ${attempt}/${maxRetries} failed:`, error);
        
        // Check if this is a retryable error
        if (error instanceof Error && error.message.includes('retryable: true')) {
          if (attempt < maxRetries) {
            // Exponential backoff with jitter
            const delay = baseDelay * Math.pow(2, attempt - 1) + Math.random() * 1000;
            console.log(`Retrying in ${Math.round(delay)}ms...`);
            await new Promise(resolve => setTimeout(resolve, delay));
            continue;
          }
        }
        
        // If not retryable or final attempt, throw the error
        throw error;
      }
    }
    
    throw lastError!;
  }

  private async handleChatMessage(message: string): Promise<Response> {
    this.ensureSystemPrompt();

    const userMessage: AgentMessage = {
      role: 'user',
      content: message,
    };
    
    await this.addChatMessage(userMessage);
    
    if (this.state.messages.length === 0) {
      throw new Error('Messages array is empty after adding user message');
    }
    
    // OpenAI function calling configuration
    const tools = [
      {
        type: "function" as const,
        function: {
          name: "execute_bash_command",
          description: "Execute a bash command in the secure sandbox environment. Use this to analyze code, run scripts, check file contents, list directories, or perform development tasks.",
          parameters: {
            type: "object",
            properties: {
              command: {
                type: "string",
                description: "The bash command to execute (e.g., 'ls -la', 'cat filename.js', 'npm install', 'git status')"
              }
            },
            required: ["command"]
          }
        }
      }
    ];

    let iterations = 0;
    while (iterations < 30) {
      let response;
      try {
        response = await this.retryOpenAICall(() => 
          this.client.chat.completions.create({
            model: "gpt-4o",
            messages: this.state.messages,
            tools,
            tool_choice: "auto"
          })
        );
      } catch (error) {
        console.error('OpenAI API error:', error);
        // Add error message to conversation so user knows what happened
        return new Response("error connecting to openai", {
          headers: { 'Content-Type': 'application/json' },
        });
      }

      const responseMessage = response.choices[0].message;
      const continueConversation = await this.handleFunctionCall(responseMessage);
      if (!continueConversation) {
        // Clean up any temporary tool result messages before ending
        this.cleanupTemporaryMessages();
        break;
      }
      iterations++;
    }
    
    // Clean up any remaining temporary messages
    this.cleanupTemporaryMessages();
    

    const finalResponseMessage = this.state.messages[this.state.messages.length - 1];
    return new Response(finalResponseMessage.content, {
      headers: { 'Content-Type': 'application/json' },
    });
  }


  private async handleFunctionCall(responseMessage: OpenAI.ChatCompletionMessage): Promise<boolean> {
      let finalContent = responseMessage.content || '';

      // Handle function calls
      if (responseMessage.tool_calls && responseMessage.tool_calls.length > 0) {
        // Add the assistant's message (if any) before the function calls
        if (finalContent.trim()) {
          const assistantMessage: AgentMessage = {
            role: 'assistant',
            content: finalContent,
          };
          await this.addChatMessage(assistantMessage);
        }
        
        for (const toolCall of responseMessage.tool_calls) {
          if (toolCall.type === 'function' && toolCall.function?.name === 'execute_bash_command') {
            const args = JSON.parse(toolCall.function.arguments);
            const result = await this.executeBashCommand(args.command);
            
            const toolResultMessage: AgentMessage = {
              role: 'system',
              content: `[TOOL RESULT] Command "${args.command}" completed:
Exit Code: ${result.exitCode}
Success: ${result.success}
${result.output ? `Output: ${result.output}` : ''}
${result.error ? `Error: ${result.error}` : ''}

You can now respond to the user or run additional commands if needed.`
            };
            
            this.state.messages.push(toolResultMessage);
          }
        }
        
        return true; 
      } else {
        const assistantMessage: AgentMessage = {
          role: 'assistant',
          content: finalContent,
        };
        await this.addChatMessage(assistantMessage);
        return false;
      }
  }

  private cleanupTemporaryMessages() {
    // Remove any system messages that contain [TOOL RESULT]
    this.state.messages = this.state.messages.filter(msg => 
      !(msg.role === 'system' && msg.content.includes('[TOOL RESULT]'))
    );
    this.setState(this.state);
  }

  private ensureSystemPrompt() {
    if (this.state.messages.length === 0 || this.state.messages[0].role !== 'system') {
      const systemMessage: AgentMessage = {
        role: 'system',
        content: this.systemPrompt,
      };
      this.state.messages.unshift(systemMessage);
      this.setState(this.state);
    }
  }

  private async addChatMessage(message: AgentMessage) {
    this.state.messages.push(message);
    
    if (this.state.messages.length > 30) {
      const systemMessageIndex = this.state.messages.findIndex(msg => msg.role === 'system');
      
      if (systemMessageIndex >= 0) {
        const systemMessage = this.state.messages[systemMessageIndex];
        const otherMessages = this.state.messages.filter(msg => msg.role !== 'system');
        const trimmedOtherMessages = otherMessages.slice(-29);
        this.state.messages = [systemMessage, ...trimmedOtherMessages];
      } else {
        this.state.messages.shift();
      }
    }
    
    this.setState(this.state);
  }
}