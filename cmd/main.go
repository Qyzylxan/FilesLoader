package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	localhost := ":8082"
	// Создаем необходимые директории
	os.MkdirAll("uploads", 0755)
	os.MkdirAll("static/css", 0755)
	os.MkdirAll("static/js", 0755)

	// Обработчики маршрутов
	http.HandleFunc("/", serveIndexPage)
	http.HandleFunc("/uploads", handleUploadFile)
	http.HandleFunc("/files", ListOfUploadedFiles)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Запуск сервера
	fmt.Printf("Сервер запущен на %s\n", localhost)
	http.ListenAndServe(localhost, nil)
}

// Функция получения сведений о запросчике
func requestLogger(r *http.Request, pageName string) {
	clientIP := r.RemoteAddr
	log.Printf("Клиент по адресу %s сделал запрос %s\n", clientIP, pageName)
}
