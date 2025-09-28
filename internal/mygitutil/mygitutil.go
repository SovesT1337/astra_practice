package mygitutil

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/google/go-github/v53/github"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"
	"x.localhost/aggbugg/internal/csvreader"
	"x.localhost/aggbugg/schemas"
)

func FetchSourceCodeContext(ctx context.Context, gitHubTasks []schemas.GitHubTask, client *github.Client, repo string) error {
	parts := strings.Split(repo, "/")
	if len(parts) < 7 {
		return fmt.Errorf("invalid repository format: %s", repo)
	}
	owner := parts[3]
	repoName := parts[4]
	ref := parts[6]

	g, ctx := errgroup.WithContext(ctx)
	results := make(chan schemas.SearchStr, len(gitHubTasks))
	
	maxWorkers := int64(10)
	sem := semaphore.NewWeighted(maxWorkers)

	var once sync.Once
	closeResults := func() {
		once.Do(func() {
			close(results)
		})
	}

	for _, task := range gitHubTasks {
		if err := sem.Acquire(ctx, 1); err != nil {
			break 
		}

		g.Go(func() error {
			t := task
			defer sem.Release(1)
			
			content, err := getFileContent(ctx, client, owner, repoName, t.URI, ref)
			if err != nil {
				return fmt.Errorf("failed to get content for %s: %w", t.URI, err)
			}

			lines := strings.Split(content, "\n")
			var lineContent string
			if t.LineNum-1 < len(lines) {
				lineContent = lines[t.LineNum-1]
			} else {
				lineContent = "<line out of range>"
			}

			result := schemas.SearchStr{
				URL:         fmt.Sprintf("https://github.com/%s/%s/", owner, repoName),
				URI:         t.URI,
				LineNum:     t.LineNum,
				LineContent: lineContent,
				ErrorText:   t.ErrorText,
			}

			select {
			case results <- result:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}

	go func() {
		if err := g.Wait(); err != nil {
			// При ошибке отменяем контекст
			closeResults()
			return
		}
		closeResults()
	}()

	if err := csvreader.Write("results.csv", results); err != nil {
		return fmt.Errorf("csv write failed: %w", err)
	}

	if err := g.Wait(); err != nil {
		return fmt.Errorf("github processing errors: %w", err)
	}

	return nil
}

func getFileContent(
	ctx context.Context,
	client *github.Client,
	owner, repo, path, ref string,
) (string, error) {
	opts := &github.RepositoryContentGetOptions{Ref: ref}
	fileContent, _, _, err := client.Repositories.GetContents(ctx, owner, repo, path, opts)
	if err != nil {
		return "", fmt.Errorf("get contents failed: %w", err)
	}

	content, err := fileContent.GetContent()
	if err != nil {
		return "", fmt.Errorf("decode content failed: %w", err)
	}

	return content, nil
}
