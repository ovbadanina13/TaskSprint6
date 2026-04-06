package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleRoot(w http.ResponseWriter, r *http.Request) {
	// http.ServeFile читает файл и отправляет его с правильными заголовками
	http.ServeFile(w, r, "index.html")
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// парсить html-форму
	// 10 << 20 = 10 МБ — максимальный размер формы в памяти, если форма больше, часть данных будет записана во временные файлы на диск
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Ошибка парсинга html-формы:"+err.Error(), http.StatusBadRequest)
		return
	}

	// получить файл из формы
	// r.FormFile возвращает: файл, заголовок файла, ошибку
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Файл не найден в форме", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// прочитать данные
	// io.ReadAll читает до EOF и возвращает []byte
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	originalText := string(data)

	// передать данные
	convert, err := service.ConvertData(string(data))
	if err != nil {
		http.Error(w, "Ошибка конвертации данных", http.StatusInternalServerError)
		return
	}

	// создать локальный файл
	originalExt := filepath.Ext(header.Filename)
	timestamp := time.Now().UTC().Format("2006-01-02_15-04-05")
	resultFileName := fmt.Sprintf("result_%s%s", timestamp, originalExt)

	// создаем файл
	resultFile, err := os.Create(resultFileName)
	if err != nil {
		http.Error(w, "Не удалось создать файл", http.StatusInternalServerError)
		return
	}
	defer resultFile.Close()

	// записываем результат в файл
	_, err = resultFile.WriteString(convert)
	if err != nil {
		http.Error(w, "Не удалось записать в файл", http.StatusInternalServerError)
		return
	}

	// Устанавливаем заголовок, чтобы браузер корректно отобразил кириллицу

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	response := fmt.Sprintf("Исходный файл: %s\n Исходный текст: %s\n Результат: %s\n Содержимое: \n%s", header.Filename, originalText, resultFileName, convert)

	fmt.Fprint(w, response)

}
