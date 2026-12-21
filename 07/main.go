package main

import (
	"fmt"
	"log"
	"time"
)

/*
Насколько я понял, в java SimpleDateFormat по умолчанию может создавать дату в таймзоне сервера, что может быть не utc. Лучше явно передать таймзону.
И SimpleDateFormat непотокобезопасен, так как состояние изменяется.
*/
func main() {
	dateString := "2024-05-13 14:30:00"
	layout := time.DateTime

	// Тут парсинг происходит в utc.
	t, err := time.Parse(layout, dateString)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Date:", t)
}
