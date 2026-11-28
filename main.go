package main

import (
	"bufio"
	"fmt"
	"nivrasql/engine"
	"nivrasql/executor"
	"os"
	"strings"
	"text/tabwriter"
)

func main() {
	db := engine.NewDatabase()
	e := executor.NewExecutor(db)

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("NivraSQL v0.1.0-dev")
	fmt.Println("Type .exit to quit")

	for {
		fmt.Print("nivra> ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		if input == ".exit" {
			break
		}

		result, err := e.ExecuteSQL(input)

		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}

		PrintResult(result)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error: ", err)
	}
}

func PrintResult(result *executor.Result) {
	if len(result.Columns) > 0 {
		w := tabwriter.NewWriter(
			os.Stdout, 0, 0, 3, ' ', 0,
		)

		for _, col := range result.Columns {
			fmt.Fprintf(w, "%s\t", col)
		}
		fmt.Fprintln(w)

		for _, row := range result.Rows {
			for _, value := range row {
				fmt.Fprintf(w, "%v\t", value)
			}
			fmt.Fprintln(w)
		}

		w.Flush()

		fmt.Printf("%d rows returned.\n", len(result.Rows))
		return
	}

	fmt.Println(result.Message)
}
