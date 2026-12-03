package logger

import (
	"log"
	"os"
)

type Logger struct {
	info *log.Logger
	err  *log.Logger
	file *os.File
}

func New(path string) (*Logger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &Logger{
		info: log.New(os.Stdout, "[INFO] ", log.LstdFlags),
		err:  log.New(os.Stderr, "[ERROR] ", log.LstdFlags),
		file: f,
	}, nil
}

func (l *Logger) Info(msg string) {
	l.info.Println(msg)
	if l.file != nil {
		l.file.WriteString("[INFO] " + msg + "\n")
	}
}

func (l *Logger) Error(msg string) {
	l.err.Println(msg)
	if l.file != nil {
		l.file.WriteString("[ERROR] " + msg + "\n")
	}
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}
