package filemanager

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
)

type FileManager struct {
	inputPath  string
	outputPath string
}

func (fm FileManager) ReadLine() ([]string, error) {
	file, err := os.Open(fm.inputPath)
	if err != nil {
		return nil, errors.New("failed to open file")
	}
	lines := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		file.Close()
		return nil, errors.New("failed to read file")
	}
	file.Close()
	return lines, nil
}

func (fm FileManager) WriteResult(data any) error {
	//method using json encoder
	// file, err := os.Create(path)
	// if err != nil {
	// 	return errors.New("failed to create file")
	// }

	// encoder := json.NewEncoder(file)
	// err = encoder.Encode(data)
	// if err != nil {
	// file.Close()
	// 	return errors.New("failed to write json data")
	// }

	// method using json marshal
	json, err := json.Marshal(data)
	if err != nil {
		return errors.New("failed to marshal json data")
	}
	err = os.WriteFile(fm.outputPath, json, 0644)
	if err != nil {
		return errors.New("failed to create file")
	}
	return nil
}
func New(inputPath, outputPath string) FileManager {
	return FileManager{
		inputPath:  inputPath,
		outputPath: outputPath,
	}
}
