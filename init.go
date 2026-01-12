package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the template store",
	Long:  `Creates the template directory structure in your home directory.`,
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	store, err := NewTemplateStore()
	if err != nil {
		return err
	}

	if err := store.Initialize(); err != nil {
		return err
	}

	fmt.Printf("✓ Template store initialized at: %s\n", store.basePath)
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Add templates: gotemp add <file-path>")
	fmt.Println("  2. List templates: gotemp list")
	fmt.Println("  3. Use templates: gotemp serve <template-name>")

	return nil
}
