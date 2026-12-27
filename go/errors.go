package main

import (
	"fmt"
	"io"
	"os"
)

// processFile открывает файл, читает данные, валидирует и закрывает его.
func processFile(path string) (err error) {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("открытие %s: %w", path, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("закрытие %s: %w", path, closeErr)
		}
	}()

	data, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("чтение %s: %w", path, err)
	}
	if len(data) == 0 {
		return fmt.Errorf("пустой файл %s", path)
	}
	return nil
}

// mustPositive паникует, если n <= 0.
func mustPositive(n int) int {
	if n <= 0 {
		panic("n должно быть положительным")
	}
	return n
}

// safeCall вызывает mustPositive и перехватывает панику через recover.
func safeCall(n int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return mustPositive(n), nil
}
