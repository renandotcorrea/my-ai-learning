package main

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/openai/openai-go/v3"
	oao "github.com/openai/openai-go/v3/option"
	"github.com/renandotcorrea/ai-studies/code-agent/tools"
)

func main() {
	loadEnvFile(".env")
	agentConfig, err := LoadAgentConfig("agent.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro ao carregar configuração do agente:", err)
		return
	}

	useLocalOllama := os.Getenv("USE_LOCAL_OLLAMA")
	localOllamaURL := os.Getenv("LOCAL_OLLAMA_URL")

	var openaiClient openai.Client

	if useLocalOllama == "true" {
		fmt.Fprintln(os.Stdout, "Usando Ollama local")
		openaiClient = openai.NewClient(oao.WithBaseURL(localOllamaURL), oao.WithAPIKey("ollama"))
	} else {
		openaiClient = openai.NewClient(openai.DefaultClientOptions()...)
		fmt.Fprintln(os.Stdout, "Usando OpenAI padrão")
	}

	fmt.Fprintln(os.Stdout, "Olá, como posso ajudá-lo?")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)

	toolMap := make(map[string]tools.Tool)
	for _, tool := range []tools.Tool{tools.ListFilesTool, tools.ReadFileTool, tools.LinesCountTool, tools.EditFileTool, tools.CreateFileTool} {
		toolMap[tool.Name] = tool
	}

	toolsForAgent := make(map[string]tools.Tool)
	for _, toolName := range agentConfig.Tools {
		if tool, ok := toolMap[toolName]; ok {
			toolsForAgent[tool.Name] = tool
		}
	}

	agent := NewAgent(&openaiClient, agentConfig.Instructions, toolsForAgent)

	if err := agent.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro ao executar o agente:", err)
	}

}
