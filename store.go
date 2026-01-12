package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	templateDirName = ".gotemp"
	configFileName  = "config.json"
)

type TemplateStore struct {
	basePath string
}

func NewTemplateStore() (*TemplateStore, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	basePath := filepath.Join(homeDir, templateDirName)

	return &TemplateStore{
		basePath: basePath,
	}, nil
}

func (ts *TemplateStore) Initialize() error {
	if err := os.MkdirAll(ts.basePath, 0755); err != nil {
		return fmt.Errorf("failed to create template directory: %w", err)
	}
	return nil
}

func (ts *TemplateStore) GetTemplatePath(templateName string) string {
	return filepath.Join(ts.basePath, templateName)
}

func (ts *TemplateStore) ListTemplates() ([]string, error) {
	entries, err := os.ReadDir(ts.basePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read template directory: %w", err)
	}

	var templates []string
	for _, entry := range entries {
		if !entry.IsDir() && entry.Name() != configFileName {
			templates = append(templates, entry.Name())
		}
	}

	return templates, nil
}

func (ts *TemplateStore) TemplateExists(templateName string) bool {
	templatePath := ts.GetTemplatePath(templateName)
	_, err := os.Stat(templatePath)
	return err == nil
}

func (ts *TemplateStore) CopyTemplate(templateName, destPath string) error {
	srcPath := ts.GetTemplatePath(templateName)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open template file: %w", err)
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

func (ts *TemplateStore) AddTemplate(srcPath, templateName string) error {
	destPath := ts.GetTemplatePath(templateName)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create template file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

func (ts *TemplateStore) RemoveTemplate(templateName string) error {
	templatePath := ts.GetTemplatePath(templateName)

	if err := os.Remove(templatePath); err != nil {
		return fmt.Errorf("failed to remove template: %w", err)
	}

	return nil
}
