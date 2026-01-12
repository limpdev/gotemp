package main

import (
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available templates",
	Long:  `Displays a list of all templates currently stored in the template directory.`,
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	store, err := NewTemplateStore()
	if err != nil {
		return err
	}

	templates, err := store.ListTemplates()
	if err != nil {
		return err
	}

	if len(templates) == 0 {
		fmt.Println("No templates found. Use 'gotemp add' to add templates.")
		return nil
	}

	fmt.Printf("Templates stored in: %s\n\n", store.basePath)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tEXTENSION\tSIZE")
	fmt.Fprintln(w, "----\t---------\t----")

	for _, template := range templates {
		ext := filepath.Ext(template)
		if ext == "" {
			ext = "(none)"
		}

		templatePath := store.GetTemplatePath(template)
		info, err := os.Stat(templatePath)
		if err != nil {
			continue
		}

		size := formatBytes(info.Size())
		fmt.Fprintf(w, "%s\t%s\t%s\n", template, ext, size)
	}

	w.Flush()

	return nil
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
