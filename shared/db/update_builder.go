package db

import (
	"encoding/json"
	"fmt"
	"strings"
)

type UpdateBuilder struct {
	setClauses []string
	args       []any
	argIndex   int
}

func NewUpdateBuilder() *UpdateBuilder {
	return &UpdateBuilder{
		setClauses: make([]string, 0, 10),
		args:       make([]any, 0, 10),
		argIndex:   1, // pgx использует 1-based индексы ($1, $2...)
	}
}

// Add добавляет SET col = $N, если isSet. val может быть nil (обнуление).
func (b *UpdateBuilder) Add(col string, isSet bool, val any) {
	if !isSet {
		return
	}
	b.args = append(b.args, val)
	b.setClauses = append(b.setClauses, fmt.Sprintf("%s = $%d", col, b.argIndex))
	b.argIndex++
}

// AddPtr добавляет SET col = $N, если isSet. Если val == nil — пишет NULL.
// Удобно вызывать как b.AddPtr("col", opt.Set, opt.Value).
func (b *UpdateBuilder) AddPtr(col string, isSet bool, val any) {
	if !isSet {
		return
	}
	if val == nil {
		b.Add(col, true, nil)
		return
	}
	b.Add(col, true, val)
}

// AddJSON сериализует val в JSON и пишет в колонку. Если isSet=false — no-op.
// Если val == nil — пишет SQL NULL (а не JSON "null").
func (b *UpdateBuilder) AddJSON(col string, isSet bool, val any) error {
	if !isSet {
		return nil
	}
	if val == nil {
		b.Add(col, true, nil)
		return nil
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", col, err)
	}
	b.Add(col, true, raw)
	return nil
}

// Build возвращает "col1 = $1, col2 = $2" и аргументы.
// Если ничего не добавлено — setClause == "".
func (b *UpdateBuilder) Build() (setClause string, args []any) {
	return strings.Join(b.setClauses, ", "), b.args
}

// NextArgIndex возвращает следующий индекс для внешних плейсхолдеров (например, WHERE user_id = $N).
func (b *UpdateBuilder) NextArgIndex() int {
	return b.argIndex
}
