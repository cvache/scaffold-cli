# Scaffold CLI

A Go CLI tool for scaffolding baseline repositories from templates.

## Installation

```bash
go build -o scaffold-cli main.go
```

## Usage

### List available templates
```bash
./scaffold-cli list
```

### Create a new project from a template
```bash
./scaffold-cli new <template-name> <project-name>
```

## How it works

1. **Templates**: Place your template repositories in the `templates/` directory
2. **Tags**: Use `{{TAG_NAME}}` in your template files to mark places for replacement
3. **Generation**: The CLI will prompt you for tag values and replace them in the generated project
4. **Git Init**: Automatically runs `git init` in the new project directory

## Template Tags

Template tags use the format `{{TAG_NAME}}` and can be placed in any file. Common examples:
- `{{PROJECT_NAME}}` - The name of the project
- `{{AUTHOR_NAME}}` - Author's name
- `{{PROJECT_DESCRIPTION}}` - Description of the project

## Example

```bash
$ ./scaffold-cli new example-template my-awesome-project
Please provide values for the following template tags:
PROJECT_NAME: My Awesome Project
PROJECT_DESCRIPTION: A cool new project
AUTHOR_NAME: John Doe
Project 'my-awesome-project' created successfully!
```