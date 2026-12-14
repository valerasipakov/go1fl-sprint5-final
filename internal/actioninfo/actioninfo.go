package actioninfo

import (
	"fmt"
	"log"
)

// DataParser разбирает запись и формирует отчёт по ней.
type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Info выводит отчёты и записывает ошибки в лог, продолжая обработку.
func Info(records []string, parser DataParser) {
	for _, record := range records {
		if err := parser.Parse(record); err != nil {
			log.Println(err)
			continue
		}

		info, err := parser.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Print(info)
	}
}
