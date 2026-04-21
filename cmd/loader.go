package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// Загрузчик одного файла

func Loader(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(128 << 20) // Макс. размер файла

	// Запись файла
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Ошибка записи файла", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Размещение файла
	dstPath := filepath.Join("uploads", handler.Filename)
	destination, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer destination.Close()

	//Хрень, которая позволяла загрузить файл полностью, а не 0б
	if _, err := io.Copy(destination, file); err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		return
	}

	log.Printf("Файл \"%s\" загружен", handler.Filename)
}

// Загрузчик нескольких файлов

func FilesLoader(w http.ResponseWriter, r *http.Request) {
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		http.Error(w, "No files uploaded", http.StatusBadRequest)
		return
	}

	var uploadedFiles []string
	var hasError bool

	for _, fileHeader := range files {
		// Открываем файл
		file, err := fileHeader.Open()
		if err != nil {
			hasError = true
			continue
		}
		defer file.Close()

		// Создаем файл на сервере
		dstPath := filepath.Join("static/uploads", filepath.Base(fileHeader.Filename))
		dst, err := os.Create(dstPath)
		if err != nil {
			hasError = true
			continue
		}
		defer dst.Close()

		// Копируем содержимое файла
		if _, err := io.Copy(dst, file); err != nil {
			hasError = true
			continue
		}

		uploadedFiles = append(uploadedFiles, fileHeader.Filename)
	}

	if hasError {
		if len(uploadedFiles) == 0 {
			http.Error(w, "Failed to upload all files", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusPartialContent)
	}

	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Uploaded %d of %d files", len(uploadedFiles), len(files)),
		"files":   uploadedFiles,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
