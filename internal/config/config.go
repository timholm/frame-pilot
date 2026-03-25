package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Config holds all runtime configuration for Frame Pilot.
type Config struct {
	Server   ServerConfig   `json:"server"`
	LLM      LLMConfig      `json:"llm"`
	Planner  PlannerConfig  `json:"planner"`
	Cache    CacheConfig    `json:"cache"`
	Billing  BillingConfig  `json:"billing"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type LLMConfig struct {
	Provider       string  `json:"provider"` // openai | anthropic | gemini
	Model          string  `json:"model"`
	APIKey         string  `json:"api_key"`
	AnthropicKey   string  `json:"anthropic_key"`
	GeminiKey      string  `json:"gemini_key"`
	MaxTokens      int     `json:"max_tokens"`
	Temperature    float64 `json:"temperature"`
	TimeoutSeconds int     `json:"timeout_seconds"`
}

type PlannerConfig struct {
	MaxFrames     int     `json:"max_frames"`
	MaxIterations int     `json:"max_iterations"`
	ConfidenceThreshold float64 `json:"confidence_threshold"`
	DiversityWeight     float64 `json:"diversity_weight"`
	TemporalWeight      float64 `json:"temporal_weight"`
	MotionWeight        float64 `json:"motion_weight"`
}

type CacheConfig struct {
	Enabled   bool   `json:"enabled"`
	MaxItems  int    `json:"max_items"`
	TTLSeconds int   `json:"ttl_seconds"`
	DiskPath  string `json:"disk_path"`
}

type BillingConfig struct {
	Enabled          bool    `json:"enabled"`
	DefaultBudget    float64 `json:"default_budget"`    // USD
	CostPerToken     float64 `json:"cost_per_token"`    // USD per 1K tokens
	CostPerFrameSent float64 `json:"cost_per_frame_sent"` // baseline cost per frame
}

// Load reads config from a JSON file and applies environment variable overrides.
func Load(path string) (*Config, error) {
	cfg := defaults()
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open config: %w", err)
		}
		defer f.Close()
		if err := json.NewDecoder(f).Decode(cfg); err != nil {
			return nil, fmt.Errorf("decode config: %w", err)
		}
	}
	applyEnv(cfg)
	return cfg, nil
}

// LoadOrDefault returns a config from the given path, or default+env if path is empty.
func LoadOrDefault(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		cfg = defaults()
		applyEnv(cfg)
	}
	return cfg
}

func defaults() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		LLM: LLMConfig{
			Provider:       "openai",
			Model:          "gpt-4o",
			MaxTokens:      4096,
			Temperature:    0.1,
			TimeoutSeconds: 60,
		},
		Planner: PlannerConfig{
			MaxFrames:           16,
			MaxIterations:       3,
			ConfidenceThreshold: 0.85,
			DiversityWeight:     0.3,
			TemporalWeight:      0.2,
			MotionWeight:        0.5,
		},
		Cache: CacheConfig{
			Enabled:    true,
			MaxItems:   1000,
			TTLSeconds: 3600,
		},
		Billing: BillingConfig{
			Enabled:          false,
			DefaultBudget:    1.0,
			CostPerToken:     0.000005, // $5 per 1M tokens
			CostPerFrameSent: 0.0001,
		},
	}
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("ANTHROPIC_API_KEY"); v != "" {
		cfg.LLM.AnthropicKey = v
	}
	if v := os.Getenv("GEMINI_API_KEY"); v != "" {
		cfg.LLM.GeminiKey = v
	}
	if v := os.Getenv("FRAME_PILOT_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}
	if v := os.Getenv("FRAME_PILOT_PROVIDER"); v != "" {
		cfg.LLM.Provider = v
	}
	if v := os.Getenv("FRAME_PILOT_MODEL"); v != "" {
		cfg.LLM.Model = v
	}
}
