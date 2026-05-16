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

// maxAttempts bounds how many times Extract re-prompts the LLM when its
// reply is not valid schema-conforming JSON.
const maxAttempts = 3

func (e *Extractor) Extract(ctx context.Context, markdown string, schemaJSON []byte) ([]byte, error) {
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

	baseUser := fmt.Sprintf("Schema:\n%s\n\nText:\n%s", string(schemaJSON), markdown)
	user := baseUser
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		raw, err := e.llm.Complete(ctx, systemPrompt, user)
		if err != nil {
			return nil, err
		}
		raw = stripFences(strings.TrimSpace(raw))
		var parsed any
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			lastErr = fmt.Errorf("llm output not json: %w (raw=%q)", err, raw)
			user = repairPrompt(baseUser, raw, lastErr)
			continue
		}
		if err := sch.Validate(parsed); err != nil {
			lastErr = fmt.Errorf("schema validation: %w", err)
			user = repairPrompt(baseUser, raw, lastErr)
			continue
		}
		return json.Marshal(parsed)
	}
	return nil, fmt.Errorf("extract failed after %d attempts: %w", maxAttempts, lastErr)
}

func repairPrompt(base, prev string, err error) string {
	return fmt.Sprintf("%s\n\nYour previous reply was rejected: %s\nPrevious reply:\n%s\n\nReply again with ONLY valid JSON matching the schema.",
		base, err.Error(), prev)
}

func stripFences(s string) string {
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
