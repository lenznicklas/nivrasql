package executor

import (
	"fmt"
	"nivrasql/engine"
	"nivrasql/parser"
)

func (e *Executor) ExecuteSelect(stmt *parser.SelectStatement) (*Result, error) {
	table, exists := e.Database.Tables[stmt.Table]

	if !exists {
		return nil, fmt.Errorf(
			"table %s does not exist", stmt.Table,
		)
	}

	var condition *engine.Condition

	if stmt.Where != nil {
		condition = &engine.Condition{
			Column:   stmt.Where.Column,
			Operator: stmt.Where.Operator,
			Value:    stmt.Where.Value,
		}
	}

	rows, err := table.Select(stmt.Columns, condition)
	if err != nil {
		return nil, err
	}

	cols := stmt.Columns

	if len(cols) == 1 && cols[0] == "*" {
		cols = []string{}

		for _, col := range table.Columns {
			cols = append(cols, col.Name)
		}
	}

	e.ExecuteSave()

	return &Result{
		Columns: cols,
		Rows:    rows,
	}, nil
}
