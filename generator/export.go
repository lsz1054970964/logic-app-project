package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// WriteJSON writes the dataset into a JSON file.
func WriteJSON(filename string, data interface{}) error {

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(data)
	if err != nil {
		return err
	}

	fmt.Println("Dataset exported to:", filename)
	return nil
}