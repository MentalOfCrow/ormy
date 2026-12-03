package clause_test

import (
	"fmt"
	"testing"

	"github.com/ormy-go/ormy/clause"
)

func TestReturning(t *testing.T) {
	results := []struct {
		Clauses []clause.Interface
		Result  string
		Vars    []interface{}
	}{
		{
			[]clause.Interface{clause.Select{}, clause.From{}, clause.Returning{
				[]clause.Column{clause.PrimaryColumn},
			}},
			"SELECT * FROM `users` RETURNING `users`.`id`", nil,
		}, {
			[]clause.Interface{clause.Select{}, clause.From{}, clause.Returning{
				[]clause.Column{clause.PrimaryColumn},
			}, clause.Returning{
				[]clause.Column{{Name: "name"}, {Name: "age"}},
			}},
			"SELECT * FROM `users` RETURNING `users`.`id`,`name`,`age`", nil,
		},
		{
			[]clause.Interface{clause.Select{}, clause.From{}, clause.Returning{
				[]clause.Column{clause.PrimaryColumn},
			}, clause.Returning{}, clause.Returning{
				[]clause.Column{{Name: "name"}, {Name: "age"}},
			}},
			"SELECT * FROM `users` RETURNING *", nil,
		},
		{
			[]clause.Interface{clause.Select{}, clause.From{}, clause.Returning{
				[]clause.Column{clause.PrimaryColumn},
			}, clause.Returning{
				[]clause.Column{{Name: "name"}, {Name: "age"}},
			}, clause.Returning{}},
			"SELECT * FROM `users` RETURNING *", nil,
		},
	}

	for idx, result := range results {
		t.Run(fmt.Sprintf("case #%v", idx), func(t *testing.T) {
			checkBuildClauses(t, result.Clauses, result.Result, result.Vars)
		})
	}
}

// Two clauses merged onto the same base must not share a backing array.
func TestReturningMergeDoesNotAliasBase(t *testing.T) {
	base := make([]clause.Column, 1, 4)
	base[0] = clause.PrimaryColumn

	merge := func(extra clause.Column) clause.Returning {
		c := clause.Clause{Expression: clause.Returning{Columns: base}}
		clause.Returning{Columns: []clause.Column{extra}}.MergeClause(&c)
		return c.Expression.(clause.Returning)
	}

	a := merge(clause.Column{Name: "name"})
	b := merge(clause.Column{Name: "age"})

	if len(a.Columns) != 2 || a.Columns[1].Name != "name" {
		t.Errorf("first merge was overwritten by the second: %v", a.Columns)
	}
	if len(b.Columns) != 2 || b.Columns[1].Name != "age" {
		t.Errorf("unexpected second merge: %v", b.Columns)
	}
	if len(base) != 1 || base[:2][1].Name != "" {
		t.Errorf("base slice was modified: %v", base[:2])
	}
}
