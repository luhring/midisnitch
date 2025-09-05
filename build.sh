#!/bin/bash

# Build script for midisnitch on macOS
# Handles the CGO compilation for rtmididrv

echo "Building midisnitch with real MIDI support..."

CGO_CXXFLAGS="-I/Library/Developer/CommandLineTools/SDKs/MacOSX15.5.sdk/usr/include/c++/v1" \
go build -o midisnitch .

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
    echo "Usage:"
    echo "  ./midisnitch              # List available MIDI ports"
    echo "  ./midisnitch -port N      # Monitor MIDI port N"
else
    echo "❌ Build failed"
    exit 1
fi