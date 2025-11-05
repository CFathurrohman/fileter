package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Category struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
	Enabled    bool     `json:"-"`
}

const configPath = "~/.config/fileter/config.json"

func main() {
	reader := bufio.NewReader(os.Stdin)
	configFile := expandPath(configPath)

	// Load existing or default categories
	categories := loadCategories(configFile)

	fmt.Println("Fileter")
	fmt.Println("-----------------------------")

	// Get source and target directories
	fmt.Print("Enter source directory: ")
	sourceDir, _ := reader.ReadString('\n')
	sourceDir = expandPath(strings.TrimSpace(sourceDir))

	fmt.Print("Enter target directory: ")
	targetDir, _ := reader.ReadString('\n')
	targetDir = expandPath(strings.TrimSpace(targetDir))

	fmt.Println("\nSelect categories to include (y/n):")
	for i := range categories {
		categories[i].Enabled = askYN(reader, fmt.Sprintf("Include %s category?", categories[i].Name))
	}

	// Add custom categories
	addCustom := askYN(reader, "\nDo you want to add a custom category?")
	for addCustom {
		fmt.Print("Enter custom category name: ")
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		fmt.Print("Enter file extensions for this category (comma-separated, e.g. .zip,.rar,.7z): ")
		extsInput, _ := reader.ReadString('\n')
		exts := splitExts(extsInput)

		categories = append(categories, Category{name, exts, true})
		fmt.Printf("Added category '%s' with extensions: %v\n", name, exts)

		addCustom = askYN(reader, "Add another custom category?")
	}

	// Save updated config
	saveCategories(configFile, categories)

	fmt.Println("\nType OK to start sorting, or anything else to cancel:")
	confirm, _ := reader.ReadString('\n')
	if strings.TrimSpace(strings.ToUpper(confirm)) != "OK" {
		fmt.Println("Operation canceled.")
		return
	}

	fmt.Println("\nStarting file categorization...")

	// Create selected target folders
	for _, cat := range categories {
		if cat.Enabled {
			os.MkdirAll(filepath.Join(targetDir, cat.Name), 0755)
		}
	}

	// Process files
	err := filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(info.Name()))
		for _, cat := range categories {
			if cat.Enabled && contains(cat.Extensions, ext) {
				dest := filepath.Join(targetDir, cat.Name, info.Name())
				os.Rename(path, dest)
				fmt.Printf("Moved %s -> %s\n", info.Name(), cat.Name)
				return nil
			}
		}

		fmt.Printf("No category matched: %s\n", info.Name())
		return nil
	})

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("\nDone. Files have been categorized successfully.")
	}
}

// === Helper Functions ===

func askYN(reader *bufio.Reader, question string) bool {
	for {
		fmt.Print(question + " (y/n): ")
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(strings.ToLower(ans))
		if ans == "y" {
			return true
		}
		if ans == "n" {
			return false
		}
		fmt.Println("Please type 'y' or 'n'.")
	}
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[1:])
		}
	}
	return path
}

func contains(list []string, ext string) bool {
	for _, e := range list {
		if e == ext {
			return true
		}
	}
	return false
}

func splitExts(input string) []string {
	parts := strings.Split(input, ",")
	var exts []string
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "" {
			continue
		}
		if !strings.HasPrefix(p, ".") {
			p = "." + p
		}
		exts = append(exts, p)
	}
	return exts
}

func loadCategories(configFile string) []Category {
	defaults := []Category{
		{"Documents", []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv", ".ppt", ".pptx"}, false},
		{"Media", []string{".jpg", ".jpeg", ".png", ".gif", ".mp4", ".mkv", ".avi", ".mp3", ".wav"}, false},
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		saveCategories(configFile, defaults)
		return defaults
	}

	var categories []Category
	err = json.Unmarshal(data, &categories)
	if err != nil {
		fmt.Println("Config file is invalid, using default categories.")
		return defaults
	}
	return categories
}

func saveCategories(configFile string, categories []Category) {
	os.MkdirAll(filepath.Dir(configFile), 0755)
	data, _ := json.MarshalIndent(categories, "", "  ")
	os.WriteFile(configFile, data, 0644)
}
