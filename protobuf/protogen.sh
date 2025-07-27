#!/bin/bash

# Script to compile all .proto files in subdirectories using grpc-go plugins

echo "🔍 Searching for .proto files..."

# Find all .proto files in subdirectories
proto_files=$(find . -name "*.proto" -type f | grep -v '^./[^/]*\.proto$')

if [ -z "$proto_files" ]; then
    echo "❌ No .proto files found in subdirectories"
    exit 1
fi

echo "📁 Found the following .proto files:"
echo "$proto_files"
echo ""

# Check if required tools are installed
if ! command -v protoc &> /dev/null; then
    echo "❌ protoc is not installed. Please install Protocol Buffers compiler."
    exit 1
fi

if ! command -v protoc-gen-go &> /dev/null; then
    echo "❌ protoc-gen-go is not installed. Please install with: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"
    exit 1
fi

if ! command -v protoc-gen-go-grpc &> /dev/null; then
    echo "❌ protoc-gen-go-grpc is not installed. Please install with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest"
    exit 1
fi

echo "✅ All required tools are installed"
echo ""

# Compile each .proto file
for proto_file in $proto_files; do
    echo "🔨 Compiling $proto_file..."
    
    protoc \
        --go_out=. \
        --go_opt=paths=source_relative \
        --go-grpc_out=. \
        --go-grpc_opt=paths=source_relative \
        "$proto_file"
    
    if [ $? -eq 0 ]; then
        echo "✅ Successfully compiled $proto_file"
    else
        echo "❌ Failed to compile $proto_file"
        exit 1
    fi
done

echo ""
echo "🎉 All .proto files compiled in generated directory successfully!"
