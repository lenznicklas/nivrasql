package executor

import (
	"nivrasql/engine"
	"reflect"
	"testing"
)

func TestExecuteSQL(t *testing.T) {
	e := NewExecutor(engine.NewDatabase())

	commands := []string{
		"CREATE TABLE users (id INT, name TEXT, age INT);",
		"INSERT INTO users VALUES (1, 'Max', 20);",
		"INSERT INTO users VALUES (2, 'Tom', 16);",
		"INSERT INTO users VALUES (3, 'Anna', 24);",
	}

	for _, cmd := range commands {
		if _, err := e.ExecuteSQL(cmd); err != nil {
			t.Fatalf("%s: %v", cmd, err)
		}
	}

	result, err := e.ExecuteSQL(
		"SELECT name FROM users WHERE age >= 18;",
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := []engine.Row{
		{"Max"},
		{"Anna"},
	}

	if !reflect.DeepEqual(result.Rows, expected) {
		t.Errorf("expected %v, got %v",
			expected, result.Rows)
	}
}
