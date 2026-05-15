package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type LLM interface {
	Complete(ctx context.Context, system, user string) (string, error)
}

type Extractor struct {
	llm LLM
}

func New(llm LLM) *Extractor { return &Extractor{llm: llm} }

const systemPrompt = `You are a strict JSON extractor. Reply with ONLY a JSON object matching the schema. No prose, no markdown fences.`

func (e *Extractor) Extract(ctx context.Context, markdown string, schemaJSON []byte) ([]byte, error) {
	user := fmt.Sprintf("Schema:\n%s\n\nText:\n%s", string(schemaJSON), markdown)
	raw, err := e.llm.Complete(ctx, systemPrompt, user)
	if err != nil {
		return nil, err
	}
	raw = stripFences(strings.TrimSpace(raw))
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("llm output not json: %w (raw=%q)", err, raw)
	}
	compiler := jsonschema.NewCompiler()
	var schemaDoc any
	_ = json.Unmarshal(schemaJSON, &schemaDoc)
	if err := compiler.AddResource("schema.json", schemaDoc); err != nil {
		return nil, err
	}
	sch, err := compiler.Compile("schema.json")
	if err != nil {
		return nil, err
	}
	if err := sch.Validate(parsed); err != nil {
		return nil, fmt.Errorf("schema validation: %w", err)
	}
	return json.Marshal(parsed)
}

func stripFences(s string) string {
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
