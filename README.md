# dellad

A daemon tool for consuming opencollection documents (opencollection.com) and helping developers define scenarios and run as a mock server.

## Using Nix

This project uses Nix with Flakes for a reproducible development environment.

### Setup

1. Enter the development shell:
   ```bash
   nix develop
   ```

2. Or use direnv for automatic activation:
   ```bash
   echo "use flake" > .envrc
   direnv allow
   ```

The development environment includes Go, protoc, grpcurl, and task.

## Running the Project

1. Generate protobuf code:
   ```bash
   task generate
   ```

2. Run the daemon:
   ```bash
   task run
   ```

   Or build and run manually:
   ```bash
   task build
   ./bin/dellad
   ```

The server runs on port 50051 by default. Use the `-port` flag to change it:
```bash
./bin/dellad -port 8080
```
