package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const candidateSchema = `{
  "type": "object",
  "properties": {
    "festivals": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string"},
          "description": {"type": "string"},
          "start_date": {"type": "string", "pattern": "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"},
          "end_date": {"type": "string", "pattern": "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"},
          "city": {"type": "string"},
          "website": {"type": "string"},
          "image": {"type": "string"},
          "source_url": {"type": "string"},
          "confidence": {"type": "number", "minimum": 0, "maximum": 1},
          "existing_id": {"type": ["integer", "null"]}
        },
        "required": ["name", "description", "start_date", "end_date", "city", "website", "image", "source_url", "confidence", "existing_id"],
        "additionalProperties": false
      }
    }
  },
  "required": ["festivals"],
  "additionalProperties": false
}`

const researchTools = "WebSearch,WebFetch"

type Runner interface {
	Run(ctx context.Context, prompt string) ([]byte, error)
}

type Claude struct {
	Binary string
	Model  string
	Budget float64
}

func (c Claude) args(prompt string) []string {
	args := []string{
		"-p", prompt,
		"--output-format", "json",
		"--json-schema", candidateSchema,
		"--tools", researchTools,
		"--allowedTools", researchTools,
		"--no-session-persistence",
		"--setting-sources", "",
		"--strict-mcp-config",
	}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	if c.Budget > 0 {
		args = append(args, "--max-budget-usd", fmt.Sprintf("%.2f", c.Budget))
	}
	return args
}

func (c Claude) Run(ctx context.Context, prompt string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "beer-scraper-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, c.Binary, c.args(prompt)...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(string(out))
		}
		return nil, fmt.Errorf("claude failed: %w: %s", err, truncate(detail, 500))
	}
	return out, nil
}

type claudeResult struct {
	IsError    bool    `json:"is_error"`
	Subtype    string  `json:"subtype"`
	Result     string  `json:"result"`
	CostUSD    float64 `json:"total_cost_usd"`
	Structured *struct {
		Festivals []Candidate `json:"festivals"`
	} `json:"structured_output"`
}

func parseClaude(out []byte) ([]Candidate, float64, error) {
	var result claudeResult
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, 0, fmt.Errorf("claude returned invalid JSON: %w", err)
	}
	if result.IsError || result.Structured == nil {
		reason := result.Subtype
		if result.Result != "" {
			reason += ": " + result.Result
		}
		if reason == "" {
			reason = "no structured output"
		}
		return nil, result.CostUSD, errors.New("claude gave no festivals: " + truncate(reason, 300))
	}
	return result.Structured.Festivals, result.CostUSD, nil
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
