package rally

import (
	_ "embed"
	"encoding/csv"
	"strings"
)

//go:embed text/umpire.csv
var umpireCSV string

// UmpireLine returns the umpire's line for key, or an empty string for an unknown key.
func UmpireLine(key string) string {
	reader := csv.NewReader(strings.NewReader(umpireCSV))
	reader.FieldsPerRecord = 2
	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	for i, record := range records {
		if i > 0 && record[0] == key {
			return record[1]
		}
	}
	return ""
}
