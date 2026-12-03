package clause

type Returning struct {
	Columns []Column
}

// Name where clause name
func (returning Returning) Name() string {
	return "RETURNING"
}

// Build build where clause
func (returning Returning) Build(builder Builder) {
	if len(returning.Columns) > 0 {
		for idx, column := range returning.Columns {
			if idx > 0 {
				builder.WriteByte(',')
			}

			builder.WriteQuoted(column)
		}
	} else {
		builder.WriteByte('*')
	}
}

// MergeClause merge order by clauses
func (returning Returning) MergeClause(clause *Clause) {
	if v, ok := clause.Expression.(Returning); ok && len(returning.Columns) > 0 {
		if v.Columns != nil {
			// Copy so sessions sharing a base query never share a backing array.
			columns := make([]Column, 0, len(v.Columns)+len(returning.Columns))
			columns = append(columns, v.Columns...)
			returning.Columns = append(columns, returning.Columns...)
		} else {
			returning.Columns = nil
		}
	}
	clause.Expression = returning
}
