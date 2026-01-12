package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var templateName string

var addCmd = &cobra.Command{
	Use:   "add [file-path]",
	Short: "Add a new template to the store",
	Long:  `Adds a file to the template store, making it available for future use.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func init() {
	addCmd.Flags().StringVarP(&templateName, "name", "n", "", "Name for the template (defaults to filename)")
}

func runAdd(cmd *cobra.Command, args []string) error {
	srcPath := args[0]

	// Check if source file exists
	if _, err := os.Stat(srcPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file '%s' does not exist", srcPath)
		}
		return fmt.Errorf("failed to access file: %w", err)
	}

	store, err := NewTemplateStore()
	if err != nil {
		return err
	}

	// Ensure template directory exists
	if err := store.Initialize(); err != nil {
		return err
	}

	// Determine template name
	finalTemplateName := templateName
	if finalTemplateName == "" {
		finalTemplateName = filepath.Base(srcPath)
	}

	// Check if template already exists
	if store.TemplateExists(finalTemplateName) {
		return fmt.Errorf("template '%s' already exists. Use 'gotemp remove' first or choose a different name", finalTemplateName)
	}

	// Add template
	if err := store.AddTemplate(srcPath, finalTemplateName); err != nil {
		return err
	}

	fmt.Printf("✓ Template '%s' added successfully\n", finalTemplateName)
	fmt.Printf("  Use 'gotemp serve %s' to use this template\n", finalTemplateName)

	return nil
}
