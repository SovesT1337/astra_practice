package csvreader

import (
	"encoding/csv"
	"os"
	"strconv"

	"x.localhost/aggbugg/schemas"
)

func Write(filename string, ch <-chan schemas.SearchStr) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"URL", "URI", "LineNum", "LineContent", "ErrorText"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for item := range ch {
		row := []string{
			item.URL,
			item.URI,
			strconv.Itoa(item.LineNum),
			item.LineContent,
			item.ErrorText,
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func Read(filename string) ([]schemas.SearchStr, error) {

	var fields []schemas.SearchStr

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	for _, record := range records[1:] {

		lineNum, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, err
		}

		item := schemas.SearchStr{
			URL:         record[0],
			URI:         record[1],
			LineNum:     lineNum,
			LineContent: record[3],
			ErrorText:   record[4],
		}
		fields = append(fields, item)
	}

	return fields, nil
}
