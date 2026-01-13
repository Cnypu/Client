package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

func main() {
	// 1. Подготовка файла
	file, err := os.Open("autumn.jpg")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// 2. Создание multipart формы
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 3. Добавление файла в форму
	part, err := writer.CreateFormFile("image", "autumn.jpg")
	if err != nil {
		panic(err)
	}

	// Копируем содержимое файла
	io.Copy(part, file)

	// 4. Добавление дополнительных параметров (опционально)
	writer.WriteField("width", "800")
	writer.WriteField("format", "webp")
	writer.WriteField("quality", "85")

	// Закрываем writer (важно!)
	writer.Close()

	// 5. Отправка запроса
	req, err := http.NewRequest("POST", "http://localhost:8080/upload", body)
	if err != nil {
		panic(err)
	}

	// Устанавливаем Content-Type с boundary
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 6. Выполнение запроса
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// 7. Чтение ответа
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Response: %s\n", respBody)
}
