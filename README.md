# Protocol Buffers & grpc Code Generation

This directory contains Protocol Buffer definitions and generated Go code for the Mirror-Map API Gateway.

## Prerequisites

Make sure you have the following tools installed:

1. **Protocol Buffers Compiler (protoc)**

   ```bash
   # On most Linux distributions
   sudo apt-get install protobuf-compiler
   # Or download from: https://github.com/protocolbuffers/protobuf/releases
   ```

2. **Go Protocol Buffers Plugin**

   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   ```

3. **Go grpc Plugin**
   ```bash
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

## Directory Structure

```
Protobuf/
├── archetype/
│   ├── archetype.proto          # Protocol Buffer definition
│   ├── archetype.pb.go          # Generated protobuf code
│   └── archetype_grpc.pb.go     # Generated grpc code
├── generate.sh                  # Automated compilation script
├── go.mod                       # Go module definition
└── README.md                    # This file
```

## Usage

### Automatic Compilation (Recommended)

Use the provided script to compile all `.proto` files in subdirectories:

```bash
./generate.sh
```

This script will:

- Find all `.proto` files in subdirectories
- Check that required tools are installed
- Compile each file with proper Go and grpc generation
- Report the results

### Manual Compilation

To compile a specific `.proto` file manually:

```bash
protoc \
    --go_out=. \
    --go_opt=paths=source_relative \
    --go-grpc_out=. \
    --go-grpc_opt=paths=source_relative \
    path/to/your/file.proto
```

### Adding New Services

1. Create a new subdirectory for your service (e.g., `user/`)
2. Add your `.proto` file in that subdirectory
3. Run `./generate.sh` to generate the Go code
4. The generated files will be placed in the same directory as your `.proto` file

## Generated Files

For each `.proto` file, two Go files are generated:

- `*.pb.go` - Contains the message definitions and serialization code
- `*_grpc.pb.go` - Contains the grpc client and server interfaces

## Go Package Structure

The generated code uses the package structure defined in each `.proto` file's `go_package` option. For example:

```protobuf
option go_package = "github.com/archetype-api/api-gateway/grpc/archetype";
```

This ensures proper import paths when using the generated code in your Go applications.

## Example Usage

```go
package main

import (
    "context"
    "log"

    "github.com/archetype-api/api-gateway/grpc/archetype"
    "google.golang.org/grpc"
)

func main() {
    // Connect to grpc server
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer conn.Close()

    // Create client
    client := archetype.NewArchetypeServiceClient(conn)

    // Make a request
    response, err := client.GetArchetypes(context.Background(), &archetype.GetArchetypesInput{})
    if err != nil {
        log.Fatalf("Request failed: %v", err)
    }

    log.Printf("Response: %v", response)
}
```
