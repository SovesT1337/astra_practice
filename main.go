package main

import (
	"context"
	"log"
	"os"

	"github.com/google/go-github/v53/github"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"x.localhost/aggbugg/internal/csvreader"
	"x.localhost/aggbugg/internal/database"
	"x.localhost/aggbugg/internal/mygitutil"
	"x.localhost/aggbugg/internal/sarifparser"
	"x.localhost/aggbugg/pkg/search"
)

var (
	githubToken         string
	databaseConnection  string
)

func loadEnvironmentVariables() {
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, using system environment variables")
	}
	
	githubToken = os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		log.Fatal("GITHUB_TOKEN environment variable is required")
	}
	
	databaseConnection = os.Getenv("DATABASE_URL")
	if databaseConnection == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
}

func main() {
	sarifFilePath := "wal-g.sarif"
	repositoryURL := "https://github.com/wal-g/wal-g/tree/v3.0.5"

	ctx := context.Background()
	loadEnvironmentVariables()

	// Setup GitHub API client
	oauthTokenSource := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: githubToken})
	httpClient := oauth2.NewClient(ctx, oauthTokenSource)
	githubClient := github.NewClient(httpClient)
	
	// Setup database connection
	db, err := database.NewConnection(ctx, databaseConnection)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Stage 1: Parsing SARIF file")
	detectedIssues, err := sarifparser.ParseFile(sarifFilePath)
	if err != nil {
		log.Fatalf("SARIF parsing failed: %v", err)
	}

	log.Println("Stage 2: Fetching source code context from GitHub")
	if err := mygitutil.FetchSourceCodeContext(
		ctx, 
		detectedIssues, 
		githubClient, 
		repositoryURL,
	); err != nil {
		log.Fatalf("Failed to fetch source context: %v", err)
	}

	log.Println("Stage 3: Reading source code context results")
	issueContexts, err := csvreader.Read("results.csv")
	if err != nil {
		log.Fatalf("Failed to read context results: %v", err)
	}

	log.Println("Stage 4: Searching for fixes in version history")
	if err := search.Search(
		ctx, 
		issueContexts, 
		db, 
		githubClient,
	); err != nil {
		log.Fatalf("Fix search failed: %v", err)
	}

	log.Println("Processing completed successfully")
}