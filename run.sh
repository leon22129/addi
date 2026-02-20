#!/bin/bash

# Set architecture based on your system (e.g., x64, x86, arm64)
ARCH="x64"

# Set environment variables
export SPEECHSDK_ROOT="$HOME/speechsdk"
export CGO_CFLAGS="-I$SPEECHSDK_ROOT/include/c_api"
export CGO_LDFLAGS="-L$SPEECHSDK_ROOT/lib/$ARCH -lMicrosoft.CognitiveServices.Speech.core"
export LD_LIBRARY_PATH="$SPEECHSDK_ROOT/lib/$ARCH:$LD_LIBRARY_PATH"

# Run the Go program with all passed arguments
exec go run . "$@"
