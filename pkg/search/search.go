package search

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/google/go-github/v53/github"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"x.localhost/aggbugg/internal/database"
	"x.localhost/aggbugg/pkg/search/utils"
	"x.localhost/aggbugg/schemas"
)

// parseGitHubURL извлекает владельца и репозиторий из URL
func parseGitHubURL(repoURL string) (owner, repo string, err error) {
	parsedURL, err := url.Parse(repoURL)
	if err != nil {
		return "", "", err
	}

	pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(pathParts) < 2 {
		return "", "", fmt.Errorf("invalid GitHub repository URL format")
	}

	return pathParts[0], pathParts[1], nil
}

func Search(ctx context.Context, records []schemas.SearchStr, db *database.PatchDB, client *github.Client) error {
	// Создаем директорию для логов
	logDir := "logs/"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("error creating log directory: %v", err)
	}

	dbChan := make(chan schemas.PatchRecord, 100)
	defer close(dbChan)

	g, ctx := errgroup.WithContext(ctx)
	
	// Семафор для ограничения параллельных запросов
	maxParallel := int64(1) // Ограничиваем 5 параллельными запросами
	sem := semaphore.NewWeighted(maxParallel)

	// Запускаем обработчик для записи в БД
	go func() {
		for record := range dbChan {
			if err := db.Insert(ctx, record); err != nil {
				log.Printf("DB insert error: %v", err)
			}
		}
	}()

	// Обрабатываем каждую запись
	for _, record := range records {
		r := record // Захватываем значение для замыкания
		branch := ""
		
		owner, repo, err := parseGitHubURL(r.URL)
		if err != nil {
			log.Printf("Error parsing repo URL %s: %v", r.URL, err)
			continue
		}

		if err := sem.Acquire(ctx, 1); err != nil {
			log.Printf("Semaphore acquire error: %v", err)
			continue
		}

		g.Go(func() error {
			defer sem.Release(1)
			
			log.Printf("Processing file: %s, line: %d", r.URI, r.LineNum)
			_, err := utils.GetLineChangeCommits(
				ctx,
				client,
				owner,
				repo,
				r.URI,
				branch,
				r.LineNum,
				r.LineContent,
				r.ErrorText,
				dbChan,
				logDir,
			)
			if err != nil {
				log.Printf("Error processing %s:%d: %v", r.URI, r.LineNum, err)
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return fmt.Errorf("processing completed with errors: %w", err)
	}

	return nil
}