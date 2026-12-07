package rally

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"strings"
)

//go:embed text/line_calls.csv
var lineCallsCSV string

// LineCall returns the line judge's call for key, or an empty string if the key is unknown.
func LineCall(key string) string {
	reader := csv.NewReader(strings.NewReader(lineCallsCSV))
	reader.FieldsPerRecord = 2
	rows, err := reader.ReadAll()
	if err != nil {
		panic(fmt.Errorf("read embedded line calls: %w", err))
	}
	if len(rows) == 0 || rows[0][0] != "key" || rows[0][1] != "call" {
		panic("invalid header in embedded line calls")
	}

	for _, row := range rows[1:] {
		if row[0] == key {
			return row[1]
		}
	}
	return ""
}
