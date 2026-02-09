package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler обрабатывает корневой эндпоинт и возвращает HTML из файла index.html
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Читаем файл index.html
	htmlContent, err := os.ReadFile("index.html")
	if err != nil {
		log.Printf("Error reading index.html: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Устанавливаем Content-Type
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(htmlContent)
}

// UploadHandler обрабатывает загрузку файла и конвертацию его содержимого
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим multipart форму
	err := r.ParseMultipartForm(10 << 20) // 10 MB max memory
	if err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Error getting file from form: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	fileData, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Конвертируем содержимое файла в строку
	data := string(fileData)

	// Передаем данные в функцию автоопределения из пакета service
	convertedData, err := service.Convert(data)
	if err != nil {
		log.Printf("Error converting data: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Создаем локальный файл для сохранения результата
	// Генерируем имя файла на основе времени
	timeStr := time.Now().UTC().String()
	// Заменяем недопустимые символы в имени файла
	fileName := strings.ReplaceAll(timeStr, ":", "-")
	fileName = strings.ReplaceAll(fileName, " ", "_")
	// Получаем расширение из оригинального файла
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	fileName = fileName + ext

	// Создаем файл
	outputFile, err := os.Create(fileName)
	if err != nil {
		log.Printf("Error creating output file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат конвертации в файл
	_, err = outputFile.WriteString(convertedData)
	if err != nil {
		log.Printf("Error writing to output file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, convertedData)
}
