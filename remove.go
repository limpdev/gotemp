package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var forceRemove bool

var removeCmd = &cobra.Command{
	Use:   "remove [template-name]",
	Short: "Remove a template from the store",
	Long:  `Deletes a template file from the template store.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRemove,
}

func init() {
	removeCmd.Flags().BoolVarP(&forceRemove, "force", "f", false, "Skip confirmation prompt")
}

func runRemove(cmd *cobra.Command, args []string) error {
	templateName := args[0]

	store, err := NewTemplateStore()
	if err != nil {
		return err
	}

	if !store.TemplateExists(templateName) {
		return fmt.Errorf("template '%s' not found", templateName)
	}

	// Confirm removal unless forced
	if !forceRemove {
		fmt.Printf("Are you sure you want to remove template '%s'? (y/N): ", templateName)
		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}

		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Println("Removal cancelled")
			return nil
		}
	}

	// Remove template
	if err := store.RemoveTemplate(templateName); err != nil {
		return err
	}

	fmt.Printf("✓ Template '%s' removed successfully\n", templateName)

	return nil
}
