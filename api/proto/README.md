# Protocol Buffer Definitions

This directory contains versioned protocol buffer definitions for dellad.

## Structure

```
proto/
├── v1/          # Version 1 API definitions
│   └── dellad.proto
├── v2/          # Version 2 API definitions (when needed)
│   └── dellad.proto
└── ...
```

## Versioning Strategy

- Each API version has its own directory (`v1/`, `v2/`, etc.)
- Proto files within each version directory should use the corresponding package name (e.g., `dellad.v1`, `dellad.v2`)
- Generated Go code will be placed in `pb/dellad/v1/`, `pb/dellad/v2/`, etc.

## Usage

### Generate all versions
```bash
task generate
```

### Generate a specific version
```bash
task generate:version VERSION=v1
```

### Watch for changes
```bash
task generate:watch
```

### Validate proto files
```bash
task proto:check
```

## Adding a New Version

1. Create a new version directory:
   ```bash
   mkdir -p proto/v2
   ```

2. Create your proto file(s) in that directory:
   ```bash
   # proto/v2/dellad.proto
   syntax = "proto3";
   package dellad.v2;
   option go_package = "github.com/chirag-bruno/dellad/pb/dellad/v2;v2";
   ```

3. Generate the code:
   ```bash
   task generate:version VERSION=v2
   ```

## Best Practices

- Keep backward compatibility in mind when creating new versions
- Document breaking changes between versions
- Use semantic versioning principles (v1, v2, etc.)
- Consider deprecating old versions before removing them
