package prop

import (
	"encoding/json"
	"os"
)

// ExportTasksJSON writes a list of tasks to a JSON file.
func ExportTasksJSON(filename string, tasks []PropTask) error {

	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(tasks)
}