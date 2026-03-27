package crawlersrc

import (
	"encoding/json"
	"os"
)

func WriteJSONReport(pages map[string]PageData, filename string) error {
	jsonData, err := json.MarshalIndent(pages, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, jsonData, 0644)
}
