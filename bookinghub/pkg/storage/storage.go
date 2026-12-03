package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// SaveFile сохраняет загруженный файл в dir и возвращает путь.
// Тема "Работа с текстовыми файлами": вложения, аватары, снапшоты.
func SaveFile(dir, filename string, src io.Reader) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	safe := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(filename))
	dst := filepath.Join(dir, safe)
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, src); err != nil {
		return "", err
	}
	return dst, nil
}

// WriteText пишет текстовый отчет (экспорт расписания, истории).
func WriteText(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// AppendLog дописывает строку в лог-файл.
func AppendLog(path, line string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line + "\n")
	return err
}
