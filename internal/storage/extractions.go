package storage

import (
	"context"
	"time"
)

func (s *Storage) SaveExtraction(ctx context.Context, url, schemaName, llmName string, result []byte) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO extractions(url, schema_name, llm_name, result_json, created_at)
        VALUES(?,?,?,?,?)
        ON CONFLICT(url, schema_name) DO UPDATE SET
          llm_name=excluded.llm_name,
          result_json=excluded.result_json,
          created_at=excluded.created_at
    `, url, schemaName, llmName, string(result), time.Now().Unix())
	return err
}
