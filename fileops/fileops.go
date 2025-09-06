package fileops

import (
	"io"
	"os"
)

func OpenFile(filename string) (*os.File, error) {
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func ReadFile(file *os.File) ([]byte, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func WriteFile(file *os.File, data []byte) error {
	_, err := file.Write(data)
	if err != nil {
		return err
	}
	return nil
}
