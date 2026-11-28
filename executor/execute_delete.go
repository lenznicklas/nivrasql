package executor

import (
	"fmt"
	"nivrasql/engine"
	"nivrasql/parser"
)

func (e *Executor) ExecuteDelete(stmt *parser.DeleteStatement) (*Result, error) {
	table, exists := e.Database.Tables[stmt.Table]

	if !exists {
		return nil, fmt.Errorf("table %s does not exist", stmt.Table)
	}

	var condition *engine.Condition

	if stmt.Where != nil {
		condition = &engine.Condition{
			Column:   stmt.Where.Column,
			Operator: stmt.Where.Operator,
			Value:    stmt.Where.Value,
		}
	}

	deleted, err := table.Delete(condition)
	if err != nil {
		return nil, err
	}

	e.ExecuteSave()

	return &Result{
		RowsAffected: deleted,
		Message:      "Rows deleted",
	}, nil

}
