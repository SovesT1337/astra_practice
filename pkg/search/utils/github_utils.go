package utils

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"crypto/md5"

	"github.com/google/go-github/v53/github"
	"golang.org/x/sync/semaphore"
	"x.localhost/aggbugg/schemas"
)

// CommitChange представляет информацию об изменении в коммите
type CommitChange struct {
	sha     string
	url     string
	author  string
	date    github.Timestamp
	message string
	oldLine string
	newLine string
}

// getFileDiffURL формирует ссылку на изменения файла в коммите
func getFileDiffURL(commitURL string, filePath string) string {
	// Создаем хеш из пути файла для GitHub
	fileHash := fmt.Sprintf("%x", md5.Sum([]byte(filePath)))
	return fmt.Sprintf("%s#diff-%s", commitURL, fileHash)
}

// GetLineChangeCommits находит коммит, который исправляет expectedContent
// #TODO с учетом переменных из errorMsg. Это на проработку. Возможно для каждого чекера надо найти особенности
func GetLineChangeCommits(ctx context.Context, client *github.Client, owner, repo, path, ref string, line int, expectedContent string, errorMsg string, dbChan chan <- schemas.PatchRecord, logDir string) ([]CommitChange, error) {
	// Проверяем входные параметры
	if client == nil {
		return nil, fmt.Errorf("GitHub клиент не инициализирован")
	}
	if owner == "" || repo == "" {
		return nil, fmt.Errorf("не указаны owner или repo")
	}
	if path == "" {
		return nil, fmt.Errorf("не указан путь к файлу")
	}
	if line <= 0 {
		return nil, fmt.Errorf("некорректный номер строки")
	}

	// Проверяем, является ли файл частью google.golang.org
	if strings.Contains(path, "google.golang.org") {
		return nil, fmt.Errorf("пропускаем поиск в google.golang.org компонентах")
	}

	// Если путь содержит github.com, меняем репозиторий
	if strings.Contains(path, "github.com") {
		parts := strings.Split(path, "github.com/")
		if len(parts) > 1 {
			pathParts := strings.Split(parts[1], "/")
			if len(pathParts) >= 2 {
				owner = pathParts[0]
				repo = pathParts[1]
				// Обновляем путь, убирая часть до репозитория
				path = strings.Join(pathParts[2:], "/")
			}
		}
	}

	// Создаем безопасное имя для лог-файла
	safeFileName := strings.ReplaceAll(path, "/", "_")
	logFile, err := os.Create(filepath.Join(logDir, fmt.Sprintf("search_%s_line_%d.log", safeFileName, line)))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания лог-файла: %v", err)
	}
	defer logFile.Close()

	// Функция для логирования
	logToFile := func(format string, args ...interface{}) {
		msg := fmt.Sprintf(format, args...)
		fmt.Print(msg)
		logFile.WriteString(msg)
	}

	logToFile("=== Начало поиска ===\n")
	logToFile("Время начала поиска: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	logToFile("Файл: %s\n", path)
	logToFile("Строка: %d\n", line)
	logToFile("Ожидаемое содержимое: %s\n", expectedContent)

	// Получаем список коммитов для файла
	opts := &github.CommitsListOptions{
		Path: path,
		ListOptions: github.ListOptions{
			PerPage: 1000,
		},
	}

	var allCommits []*github.RepositoryCommit
	for {
		commits, resp, err := client.Repositories.ListCommits(ctx, owner, repo, opts)
		if err != nil {
			return nil, fmt.Errorf("ошибка получения коммитов: %v", err)
		}
		allCommits = append(allCommits, commits...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	if len(allCommits) == 0 {
		return nil, fmt.Errorf("не найдено коммитов для файла %s", path)
	} else {
		logToFile("Найдено коммитов: %d\n\n", len(allCommits))
	}

	var matchingCommits []CommitChange

	// Убираем слеши в начале пути
	path = strings.TrimPrefix(path, "/")

	// Создаем файл для логирования
	fileName := filepath.Base(path)
	logFile, err = os.Create(filepath.Join(logDir, fmt.Sprintf("search_%s_line_%d.log", fileName, line)))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания лог-файла: %v", err)
	}
	defer logFile.Close()

	// Функция для логирования
	logToFile = func(format string, args ...interface{}) {
		message := fmt.Sprintf(format, args...)
		logFile.WriteString(message) // Записываем в файл
	}

	logToFile("=== Поиск коммитов для файла %s ===\n", path)
	logToFile("Время начала поиска: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	logToFile("Ищем коммит, который исправляет строку:\n%s\n", expectedContent)

	// Создаем канал для результатов
	type CommitResult struct {
		commit *CommitChange
		err    error
	}
	resultChan := make(chan CommitResult)

	var wg sync.WaitGroup

	// Добавляем семафор для ограничения параллелизма
	maxWorkers := int64(10) // Максимум 10 одновременных запросов
	sem := semaphore.NewWeighted(maxWorkers)

	// Функция для обработки коммитов в горутине
	processCommits := func(commit *github.RepositoryCommit) {
		defer wg.Done()

		// Захватываем семафор перед выполнением запроса
		if err := sem.Acquire(ctx, 1); err != nil {
			resultChan <- CommitResult{err: fmt.Errorf("не удалось захватить семафор: %v", err)}
			return
		}
		defer sem.Release(1)

		commitDetails, _, err := client.Repositories.GetCommit(ctx, owner, repo, commit.GetSHA(), nil)
		if err != nil {
			resultChan <- CommitResult{err: fmt.Errorf("ошибка получения деталей коммита %s: %v", commit.GetSHA(), err)}
			return
		}

		logToFile("\nПроверяем коммит:\n")
		logToFile("SHA: %s\n", commit.GetSHA())
		logToFile("URL: %s\n", commit.GetHTMLURL())

		// Проверяем изменения в файле
		for _, file := range commitDetails.Files {
			if file.GetFilename() != path {
				continue
			}

			logToFile("\nПроверяем файл: %s\n", file.GetFilename())
			logToFile("Статус файла: %s\n", file.GetStatus())
			logToFile("Патч доступен: %v\n", file.GetPatch() != "")
			logToFile("Файл в коммите %s и целевой файл %s \n", file.GetFilename(), path)

			logToFile("\nНайден целевой файл %s!\n", file.GetFilename())

			if file.GetPatch() == "" {
				logToFile("Патч недоступен для этого файла\n")
				continue
			}

			patchLines := strings.Split(file.GetPatch(), "\n")

			// Выводим все измененные строки
			logToFile("\nИзмененные строки:\n")
			for i := 0; i < len(patchLines); i++ {
				if strings.HasPrefix(patchLines[i], "-") {
					removedLine := strings.TrimPrefix(patchLines[i], "-")
					normalizedRemovedLine := strings.TrimSpace(removedLine)
					normalizedExpectedLine := strings.TrimSpace(expectedContent)

					logToFile("\nУдаленная строка: %s\n", removedLine)

					// Проверяем совпадение с искомой строкой
					if strings.Contains(normalizedRemovedLine, normalizedExpectedLine) {
						logToFile("!!! Искомая строка была изменена !!!\n")

						// Если есть следующая строка (добавленная), сохраняем коммит
						if i+1 < len(patchLines) && strings.HasPrefix(patchLines[i+1], "+") {
							addedLine := strings.TrimPrefix(patchLines[i+1], "+")
							resultChan <- CommitResult{
								commit: &CommitChange{
									sha:     commit.GetSHA(),
									url:     commit.GetHTMLURL(),
									author:  commit.GetAuthor().GetLogin(),
									date:    commit.GetCommit().GetAuthor().GetDate(),
									message: commit.GetCommit().GetMessage(),
									oldLine: removedLine,
									newLine: addedLine,
								},
							}
						}
					}

					// Проверяем следующую строку, если она есть и начинается с '+'
					if i+1 < len(patchLines) && strings.HasPrefix(patchLines[i+1], "+") {
						addedLine := strings.TrimPrefix(patchLines[i+1], "+")
						logToFile("Добавленная строка: %s\n", addedLine)
						i++ // Пропускаем следующую строку, так как мы её уже обработали
					}
				}
			}

		}

	}

	for _, commit := range allCommits {
		wg.Add(1)
		go processCommits(commit)
	}

	// Запускаем горутину для закрытия канала после завершения всех обработчиков
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Собираем результаты
	for result := range resultChan {
		if result.err != nil {
			logToFile("Ошибка обработки коммита: %v\n", result.err)
			continue
		}
		
		if result.commit != nil {
			matchingCommits = append(matchingCommits, *result.commit)

			// Тут запишем результат в БД
			dbChan <- schemas.PatchRecord{
				File:       path,
				Line:       line,
				CommitURL:  result.commit.url,
				CommitText: result.commit.message,
				Author:     result.commit.author,
				Date:       result.commit.date.Time,
				CommitSHA:  result.commit.sha,
				OldLine:    result.commit.oldLine,
				NewLine:    result.commit.newLine,
			}
		}
	}

	// Выводим список всех найденных коммитов
	if len(matchingCommits) > 0 {
		logToFile("\n=== Список коммитов с изменениями ===\n")
		for i, commit := range matchingCommits {
			logToFile("\nКоммит #%d:\n", i+1)
			logToFile("SHA: %s\n", commit.sha)
			logToFile("URL: %s\n", commit.url)
			logToFile("Изменения в файле: %s\n", getFileDiffURL(commit.url, path))
			logToFile("Автор: %s\n", commit.author)
			logToFile("Дата: %s\n", commit.date.Format("2006-01-02 15:04:05"))
			logToFile("Сообщение: %s\n", commit.message)
			logToFile("Старая строка: %s\n", commit.oldLine)
			logToFile("Новая строка: %s\n", commit.newLine)
		}
	} else {
		logToFile("\nКоммиты с изменениями не найдены\n")
	}

	logToFile("\n=== Поиск завершен ===\n")
	logToFile("Время окончания поиска: %s\n", time.Now().Format("2006-01-02 15:04:05"))

	if len(matchingCommits) > 0 {
		return matchingCommits, nil
	}
	return nil, fmt.Errorf("коммит с нужными изменениями не найден")
}