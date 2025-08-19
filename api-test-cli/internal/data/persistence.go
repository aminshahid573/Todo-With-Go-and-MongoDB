package data

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

const dataFileName = ".apitool_data.json"

func dataPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, dataFileName)
}

// SaveData saves the entire application data to a file.
func SaveData(data *AppData) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataPath(), b, 0644)
}

// LoadData loads the application data from a file, or returns default data.
func LoadData() (*AppData, error) {
	p := dataPath()
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return createDefaultData(), nil
	}

	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}

	var data AppData
	if err := json.Unmarshal(b, &data); err != nil {
		// If unmarshalling fails, could be corrupt. Return default.
		return createDefaultData(), err
	}
	return &data, nil
}

func createDefaultData() *AppData {
	return &AppData{
		Collections: []*Collection{
			{
				Name: "Sample Collection",
				Items: []*RequestItem{
					{
						ID:     uuid.NewString(),
						Name:   "Sample GET Request",
						Method: "GET",
						URL:    "https://jsonplaceholder.typicode.com/posts/1",
						Headers: map[string]string{
							"Accept":     "application/json",
							"User-Agent": "API-Tool/1.0",
						},
					},
					{
						ID:     uuid.NewString(),
						Name:   "Sample POST Request",
						Method: "POST",
						URL:    "https://jsonplaceholder.typicode.com/posts",
						Headers: map[string]string{
							"Content-Type": "application/json",
							"Accept":       "application/json",
						},
						Body: `{
  "title": "foo",
  "body": "bar",
  "userId": 1
}`,
					},
				},
			},
		},
		History: []*RequestItem{},
	}
}
