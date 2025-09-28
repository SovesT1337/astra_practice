package schemas

import "time"

// SARIF структуры для парсинга
type Sarif struct {
	Runs []Run `json:"runs"`
}

type Run struct {
	Results []Result `json:"results"`
}

type Result struct {
	Locations []Location `json:"locations"`
	Message   Message    `json:"message"`
}

type Location struct {
	PhysicalLocation PhysicalLocation `json:"physicalLocation"`
}

type PhysicalLocation struct {
	ArtifactLocation ArtifactLocation `json:"artifactLocation"`
	Region           Region           `json:"region"`
}

type ArtifactLocation struct {
	URI string `json:"uri"`
}

type Region struct {
	StartLine int     `json:"startLine"`
	Snippet   Snippet `json:"snippet"`
}

type Snippet struct {
	Text string `json:"text"`
}

type Message struct {
	Text string `json:"text"`
}

type SearchStr struct {
	URL         string
	URI         string
	LineNum     int
	LineContent string
	ErrorText   string
}

type GitHubTask struct {
	URI       string
	LineNum   int
	ErrorText string
}

type PatchRecord struct {
	File       string
	Line       int
	CommitURL  string    // Ссылка на коммит
	CommitText string    // Текст коммита
	Author     string    // Автор коммита
	Date       time.Time // Дата коммита
	CommitSHA  string
	OldLine    string
	NewLine    string
}
