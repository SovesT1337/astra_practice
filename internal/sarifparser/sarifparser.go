package sarifparser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"x.localhost/aggbugg/schemas"
)

func ParseFile(filePath string) ([]schemas.GitHubTask, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var report schemas.Sarif
	err = json.Unmarshal(data, &report)
	if err != nil {
		return nil, err
	}

	gitHubTasks := prepareSarif(report)

	return gitHubTasks, nil
}

func prepareSarif(report schemas.Sarif) (gitHubTasks []schemas.GitHubTask) {
	for _, run := range report.Runs {
		for _, result := range run.Results {
			if len(result.Locations) == 0 {
				continue
			}

			loc := result.Locations[0].PhysicalLocation
			if loc.ArtifactLocation.URI == "" || loc.Region.StartLine == 0 {
				continue
			}

			uri := strings.TrimPrefix(loc.ArtifactLocation.URI, "/build/")
			uri = filepath.ToSlash(uri)
			if strings.Contains(uri, "vendor/") {
				continue
			}

			task := schemas.GitHubTask{
				URI:       uri,
				LineNum:   loc.Region.StartLine,
				ErrorText: result.Message.Text,
			}
			gitHubTasks = append(gitHubTasks, task)
		}
	}
	return
}
