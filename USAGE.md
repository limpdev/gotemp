# gotemp - Usage Guide

## Building the Tool

```bash

# Navigate to project directory

cd gotemp

# Download dependencies

go mod download

# Build the binary

go build -o gotemp

# Or use the Makefile

make build

# Install system-wide (optional)

sudo make install
```

## First-Time Setup

```bash

# Initialize the template store

./gotemp init

# This creates ~/.gotemp/ in your home directory

```

## Common Workflows

### Setting Up Your CSS Template for Wails Projects

```bash

# Add your custom CSS file

./gotemp add examples/styles.css --name css

# Verify it was added

./gotemp list

# Output:

# Templates stored in: /home/username/.gotemp

#

# NAME  EXTENSION  SIZE

# ----  ---------  ----

# css   .css       3.1 KB

```

### Using Templates in a New Project

```bash

# Create a new Wails project

cd ~/projects
wails init -n my-app

# Navigate to your project

cd my-app/frontend

# Copy the CSS template

gotemp serve css

# Output:

# ✓ Template 'css' copied to './css'

```

### Organizing Multiple Templates

```bash

# Add various templates for different use cases

gotemp add ~/.config/go-main-template.go --name go-main
gotemp add ~/.config/docker-compose.yml --name docker
gotemp add ~/.config/.gitignore --name gitignore
gotemp add ~/.config/tailwind.config.js --name tailwind

# List all templates

gotemp list

# Output:

# Templates stored in: /home/username/.gotemp

#

# NAME      EXTENSION  SIZE

# ----      ---------  ----

# css       .css       3.1 KB

# docker    .yml       512 B

# gitignore (none)     89 B

# go-main   .go        1.2 KB

# tailwind  .js        456 B

```

### Custom Output Names and Locations

```bash

# Serve to specific directory with custom name

gotemp serve css --output main.css --dir ./src/assets

# Or use short flags

gotemp serve css -o styles.css -d ./frontend/assets

# Serve to current directory with different name

gotemp serve go-main -o main.go
```

### Updating Templates

```bash

# Remove old version

gotemp remove css --force

# Add updated version

gotemp add ./updated-styles.css --name css
```

## Advanced Usage

### Creating Template Variations

```bash

# Add different CSS templates for different frameworks

gotemp add react-styles.css --name css-react
gotemp add vue-styles.css --name css-vue
gotemp add vanilla-styles.css --name css-vanilla

# Use the appropriate one

gotemp serve css-react -o styles.css
```

### Quick Project Setup Script

Create a shell script for rapid project initialization:

```bash
#!/bin/bash

# setup-project.sh

PROJECT_NAME=$1

mkdir -p $PROJECT_NAME
cd $PROJECT_NAME

gotemp serve go-main -o main.go
gotemp serve docker
gotemp serve gitignore -o .gitignore

echo "✓ Project $PROJECT_NAME initialized with templates"
```

## Template Store Location

All templates are stored in: `~/.gotemp/`

You can manually add files here or use the CLI:

```bash

# View template directory

ls -la ~/.gotemp/

# Manually copy a file (not recommended)

cp my-file.txt ~/.gotemp/my-file.txt

# Better: use the CLI

gotemp add my-file.txt --name my-file.txt
```

## Troubleshooting

### Template Already Exists

```bash

# Error: template 'css' already exists

gotemp remove css
gotemp add new-styles.css --name css
```

### File Already Exists in Destination

```bash

# Error: file 'css' already exists in destination

# Either remove the existing file or use a different output name

gotemp serve css -o styles-v2.css
```

### Template Not Found

```bash

# List available templates

gotemp list

# Check spelling of template name

gotemp serve CSS  # Won't work (case-sensitive)
gotemp serve css  # Correct
```

## Tips and Best Practices

1. **Use descriptive names**: Instead of `template1`, use `css-wails` or `go-main-http`

2. **Version your templates**: Add version numbers if you maintain multiple versions
   ```bash
   gotemp add styles.css --name css-v1
   gotemp add new-styles.css --name css-v2
   ```

3. **Backup your templates**: The `~/.gotemp/` directory contains all your templates
   ```bash
   tar -czf gotemp-backup.tar.gz ~/.gotemp/
   ```

4. **Share templates across machines**: Copy the `~/.gotemp/` directory or individual files
   ```bash
   scp -r ~/.gotemp/ user@remote:~/
   ```

5. **Keep templates generic**: Use placeholders for project-specific values
   ```css
   /* In your CSS template */
   :root {
     --project-primary: #007bff; /* TODO: Update color */
   }
   ```

## Integration with IDEs

### VS Code Snippet

Add to your shell configuration:

```bash

# .bashrc or .zshrc

alias gtcss='gotemp serve css'
alias gtgo='gotemp serve go-main -o main.go'
alias gtdocker='gotemp serve docker'
```

### Custom Functions

```bash

# Add to shell config

gtnew() {
  mkdir -p "$1"
  cd "$1"
  gotemp serve go-main -o main.go
  gotemp serve gitignore -o .gitignore
  go mod init "$1"
  echo "✓ Go project $1 initialized"
}

# Usage

gtnew myproject
```

## Future Enhancements

The tool is designed to be extended. Potential additions:

- Variable substitution in templates
- Template categories/subdirectories
- Remote template repositories
- Template versioning with git
- Batch operations
- Configuration file support
