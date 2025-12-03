package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	templatesDir = "templates"
	tagPattern   = `\{\{([^}]+)\}\}`
)

type TagReplacement struct {
	Name  string
	Value string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: scaffold-cli <command> [args]")
		fmt.Println("Commands:")
		fmt.Println("  new <template-name> <project-name> - Create new project from template")
		fmt.Println("  list                                - List available templates")
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "new":
		if len(os.Args) < 4 {
			fmt.Println("Usage: scaffold-cli new <template-name> <project-name>")
			os.Exit(1)
		}
		templateName := os.Args[2]
		projectName := os.Args[3]
		createProject(templateName, projectName)
	case "list":
		listTemplates()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func listTemplates() {
	templates, err := os.ReadDir(templatesDir)
	if err != nil {
		fmt.Printf("Error reading templates directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Available templates:")
	for _, template := range templates {
		if template.IsDir() {
			fmt.Printf("  - %s\n", template.Name())
		}
	}
}

func createProject(templateName, projectName string) {
	templatePath := filepath.Join(templatesDir, templateName)
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		fmt.Printf("Template '%s' does not exist\n", templateName)
		os.Exit(1)
	}

	tags := collectTags(templatePath)
	replacements := promptForTagValues(tags)

	err := copyAndProcessTemplate(templatePath, projectName, replacements)
	if err != nil {
		fmt.Printf("Error creating project: %v\n", err)
		os.Exit(1)
	}

	err = runGitInit(projectName)
	if err != nil {
		fmt.Printf("Warning: Failed to initialize git repository: %v\n", err)
	}

	fmt.Printf("Project '%s' created successfully!\n", projectName)
}

func collectTags(templatePath string) []string {
	tagSet := make(map[string]bool)
	re := regexp.MustCompile(tagPattern)

	err := filepath.Walk(templatePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		// Check tags in file and directory names
		relPath, err := filepath.Rel(templatePath, path)
		if err != nil {
			return err
		}
		
		matches := re.FindAllStringSubmatch(relPath, -1)
		for _, match := range matches {
			if len(match) > 1 {
				tagSet[strings.TrimSpace(match[1])] = true
			}
		}
		
		if !info.IsDir() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			
			matches := re.FindAllStringSubmatch(string(content), -1)
			for _, match := range matches {
				if len(match) > 1 {
					tagSet[strings.TrimSpace(match[1])] = true
				}
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error scanning for tags: %v\n", err)
		os.Exit(1)
	}

	var tags []string
	for tag := range tagSet {
		tags = append(tags, tag)
	}
	return tags
}

func promptForTagValues(tags []string) []TagReplacement {
	var replacements []TagReplacement
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Please provide values for the following template tags:")
	for _, tag := range tags {
		fmt.Printf("%s: ", tag)
		value, _ := reader.ReadString('\n')
		value = strings.TrimSpace(value)
		replacements = append(replacements, TagReplacement{
			Name:  tag,
			Value: value,
		})
	}

	return replacements
}

func copyAndProcessTemplate(templatePath, projectName string, replacements []TagReplacement) error {
	err := os.MkdirAll(projectName, 0755)
	if err != nil {
		return err
	}

	return filepath.Walk(templatePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(templatePath, path)
		if err != nil {
			return err
		}

		// Replace tags in file and directory names
		processedRelPath := replaceTagsInContent(relPath, replacements)
		destPath := filepath.Join(projectName, processedRelPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		// Ensure the directory exists for the processed file path
		destDir := filepath.Dir(destPath)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return err
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		content, err := io.ReadAll(srcFile)
		if err != nil {
			return err
		}

		processedContent := replaceTagsInContent(string(content), replacements)

		return os.WriteFile(destPath, []byte(processedContent), info.Mode())
	})
}

func replaceTagsInContent(content string, replacements []TagReplacement) string {
	for _, replacement := range replacements {
		tagRegex := regexp.MustCompile(fmt.Sprintf(`\{\{\s*%s\s*\}\}`, regexp.QuoteMeta(replacement.Name)))
		content = tagRegex.ReplaceAllString(content, replacement.Value)
	}
	return content
}

func runGitInit(projectPath string) error {
	cmd := exec.Command("git", "init")
	cmd.Dir = projectPath
	return cmd.Run()
}