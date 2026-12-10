export default function(api) {
  api.registerProvider("ollama", {
    baseUrl: "http://localhost:11434/v1",
    apiKey: "ollama",
    models: [{
      id: "qwen36-a3b-agent",
      api: "openai-completions",
      contextWindow: 131072,
      maxTokens: 8192,
      input: ["text"],
      reasoning: true,
      cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 }
    }]
  });
}
