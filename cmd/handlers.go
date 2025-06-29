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

func serveIndexPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	requestLogger(r, "index.html")
	http.ServeFile(w, r, "static/index.html")

}

func handleUploadFile(w http.ResponseWriter, r *http.Request) {

	requestLogger(r, "handleUploadFile")
	// Загрузчик файлов
	//Loader(w, r)
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(50 << 20) // Макс. размер файла

	// Получаем все файлы из формы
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
		dstPath := filepath.Join("uploads", filepath.Base(fileHeader.Filename))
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
		// Вывод в консоль сведений о загруженных файлах
		log.Printf("Файл \"%s\" загружен", fileHeader.Filename)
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

// Вывод списка раннее загруженных файлов
func ListOfUploadedFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requestLogger(r, "List Of Upload Files")

	files, err := os.ReadDir("uploads")
	if err != nil {
		if os.IsNotExist(err) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("[]"))
			return
		}
		http.Error(w, "Error reading files", http.StatusInternalServerError)
		return

	}
	var fileInfos []map[string]interface{}
	for _, file := range files {
		if !file.IsDir() {
			info, err := file.Info()
			if err != nil {
				continue
			}
			fileInfos = append(fileInfos, map[string]interface{}{
				"name": file.Name(),
				"size": info.Size(),
			})
		}
	}
	// Без этого участка список загруженных файлов не отображается
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fileInfos)
}
