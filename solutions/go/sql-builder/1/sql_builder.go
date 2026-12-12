package sqlbuilder

import "strings"

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var sb strings.Builder

	sb.WriteString("SELECT ")

	// Если колонки не указаны, выбираем все.
	if len(columns) == 0 {
		sb.WriteByte('*')
	}

	// Перечисляем колонки через запятую.
	for i, col := range columns {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(col)
	}

	sb.WriteString(" FROM ")
	sb.WriteString(table)
	sb.WriteByte(';')

	return sb.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	queries := make([]string, 0, len(rows))
	var sb strings.Builder

	for _, row := range rows {
		// Пропускаем пустые строки.
		if len(row) == 0 {
			continue
		}

		// Очищаем builder перед новым запросом.
		sb.Reset()

		sb.WriteString("INSERT INTO ")
		sb.WriteString(table)
		sb.WriteString(" (")

		// Собираем названия колонок.
		for i, cell := range row {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(cell.Column)
		}

		sb.WriteString(") VALUES (")

		// Собираем значения в одинарных кавычках.
		for i, cell := range row {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteByte('\'')
			sb.WriteString(cell.Value)
			sb.WriteByte('\'')
		}

		sb.WriteString(");")

		// Добавляем готовый запрос в результат.
		queries = append(queries, sb.String())
	}

	return queries
}
