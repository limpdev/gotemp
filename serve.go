package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	outputName string
	outputDir  string
)

var serveCmd = &cobra.Command{
	Use:   "serve [template-name]",
	Short: "Copy a template to the current directory",
	Long:  `Copies the specified template file from the store to your current working directory.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runServe,
}

func init() {
	serveCmd.Flags().StringVarP(&outputName, "output", "o", "", "Output filename (defaults to template name)")
	serveCmd.Flags().StringVarP(&outputDir, "dir", "d", ".", "Output directory (defaults to current directory)")
}

func runServe(cmd *cobra.Command, args []string) error {
	templateName := args[0]

	store, err := NewTemplateStore()
	if err != nil {
		return err
	}

	if !store.TemplateExists(templateName) {
		return fmt.Errorf("template '%s' not found", templateName)
	}

	// Determine output filename
	finalOutputName := outputName
	if finalOutputName == "" {
		finalOutputName = templateName
	}

	// Build destination path
	destPath := filepath.Join(outputDir, finalOutputName)

	// Check if file already exists
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("file '%s' already exists in destination", destPath)
	}

	// Copy template
	if err := store.CopyTemplate(templateName, destPath); err != nil {
		return err
	}

	fmt.Printf("✓ Template '%s' copied to '%s'\n", templateName, destPath)

	return nil
}
