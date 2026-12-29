package pkg

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/imports"
)

func IsFileExists(filename string) bool {
	info, err := os.Stat(filename)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func ensureDir(path *string, folderName string) (string, error) {
	dir := filepath.Join(*path, folderName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func GoFileGenerator(
	path *string,
	folderName,
	fileName,
	template string) error {
	if _, err := ensureDir(path, folderName); err != nil {
		return err
	}
	fn := filepath.Join(*path, fileName)

	opts := &imports.Options{
		Comments:  true,
		TabWidth:  8,
		TabIndent: true,
		Fragment:  false,
	}

	formatted, err := imports.Process(fn, []byte(template), opts)
	if err != nil {
		return err
	}
	return os.WriteFile(fn, formatted, 0644)
}

func GenericFileGenerator(
	path *string,
	folderName,
	fileName,
	template string) error {
	if _, err := ensureDir(path, folderName); err != nil {
		return err
	}
	fn := filepath.Join(*path, fileName)

	cleanTemplate := template
	if strings.HasSuffix(fileName, ".yaml") || strings.HasSuffix(fileName, ".yml") {
		cleanTemplate = strings.ReplaceAll(template, "\t", "  ")
	}

	if err := os.WriteFile(fn, []byte(cleanTemplate), 0644); err != nil {
		return err
	}
	if strings.HasSuffix(fileName, ".sh") {
		if err := os.Chmod(fn, 0755); err != nil {
			return err
		}
	}
	return nil
}
