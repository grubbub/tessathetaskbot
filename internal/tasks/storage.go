package tasks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func dataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(home, ".tessathetaskbot")
	err = os.MkdirAll(dir, 0755)
	return dir, err
}

func todayFile() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}

	name := time.Now().Format("2006-01-02") + ".json"
	return filepath.Join(dir, name), nil
}

func LoadTasks() ([]Task, error) {
	file, err := todayFile()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(file); os.IsNotExist(err) {
		return []Task{}, nil
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func SaveTasks(tasks []Task) error {
	file, err := todayFile()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(file, data, 0644)
}
