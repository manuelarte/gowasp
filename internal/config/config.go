package config

type Config struct {
	Address   string `env:"ADDRESS" envDefault:":8083"`
	WebPath   string `env:"WEB_PATH" envDefault:"web"`
	LLMURL    string `env:"LLM_URL" envDefault:"http://localhost:11434/v1/chat/completions"`
	LLMModel  string `env:"LLM_MODEL" envDefault:"llama3.2"`
	LLMAPIKey string `env:"LLM_API_KEY"`
}
