# gotemp

A CLI tool for managing and serving template files across your projects.

## Installation

```bash
go install
```

Or build from source:

```bash
go build -o gotemp
```

Then move the binary to your PATH.

## Quick Start

1. Initialize the template store:

```bash
gotemp init
```

2. Add your first template:

```bash
gotemp add styles.css --name css
```

3. Use it in a new project:

```bash
cd ~/new-project
gotemp serve css
```

## Usage

### Initialize Template Store

```bash
gotemp init
```

Creates the template directory at `~/.gotemp/`.

### Add Templates

```bash

# Add with automatic naming (uses filename)

gotemp add ./my-template.css

# Add with custom name

gotemp add ./styles.css --name css

# Add with short flag

gotemp add ./config.json -n json-config
```

### List Templates

```bash
gotemp list
```

Shows all available templates with their extensions and sizes.

### Serve Templates

```bash

# Copy template to current directory

gotemp serve css

# Copy with different output name

gotemp serve css --output styles.css

# Copy to specific directory

gotemp serve css --dir ./assets

# Using short flags

gotemp serve css -o main.css -d ./src
```

### Remove Templates

```bash

# Remove with confirmation

gotemp remove css

# Force remove without confirmation

gotemp remove css --force
gotemp remove css -f
```

## Directory Structure

Templates are stored in `~/.gotemp/` in your home directory:

```
~/.gotemp/
  ├── css
  ├── main.go
  ├── config.json
  └── docker-compose.yml
```

## Examples

### Setting Up CSS Template

```bash

# Create your preferred CSS template

cat > styles.css << 'EOF'
:root {
  --primary-color: #007bff;
  --secondary-color: #6c757d;
  --font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto;
}

- {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: var(--font-family);
  line-height: 1.6;
}
EOF

# Add to template store

gotemp add styles.css --name css

# Use in new Wails project

cd ~/projects/my-wails-app
gotemp serve css
```

### Managing Multiple Templates

```bash

# Add various templates

gotemp add main.go --name go-main
gotemp add docker-compose.yml --name docker
gotemp add .gitignore --name gitignore
gotemp add wails.json --name wails-config

# List all

gotemp list

# Use them as needed

gotemp serve go-main -o main.go
gotemp serve docker
gotemp serve gitignore
```

## Features

- Simple file-based storage in `~/.gotemp/`
- Dynamic template discovery
- Custom naming support
- Safe file operations (no overwrites)
- Extension preservation
- Clean CLI interface with Cobra

## Future Enhancements

Potential features for future versions:

- Template categories/folders
- Variable substitution in templates
- Template versioning
- Batch operations
- Template syncing across machines
- Custom template locations

## License

MIT
