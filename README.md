# MIDISnitch

A real-time MIDI message monitor that displays MIDI data from hardware and software sources.

## Features

- Lists all available MIDI input ports on your system
- Real-time monitoring of MIDI messages with hex dumps
- Decodes common MIDI messages (Note On/Off, Control Change, Program Change, etc.)
- Works with hardware MIDI interfaces, virtual MIDI ports, and software MIDI sources

## Installation

### Prerequisites

- Go 1.19 or later
- macOS with Xcode Command Line Tools

**Note**: Windows and Linux support are not explicitly supported yet.

### Install with go install

```bash
CGO_CXXFLAGS="-I/Library/Developer/CommandLineTools/SDKs/MacOSX15.5.sdk/usr/include/c++/v1" go install github.com/luhring/midisnitch@latest
```

## Usage

### List Available MIDI Ports
```bash
midisnitch
```
This will display all available MIDI input ports with their index numbers.

### Monitor a MIDI Port
```bash
midisnitch -port N
```
Replace `N` with the port number from the list above.

### Example Output
```
Available MIDI input ports:
  [0] IAC Driver Bus 1
  [1] mioXM DIN 1
  [2] Logic Pro Virtual Out

Specify a port number with the -port flag.
```

```bash
midisnitch -port 1
```
```
Listening on MIDI port: [mioXM DIN 1]...
[mioXM DIN 1]  90 3C 7F  | Note On     | Ch 1 | Note C4  | Velocity 127
[mioXM DIN 1]  80 3C 40  | Note Off    | Ch 1 | Note C4
[mioXM DIN 1]  B0 07 64  | Control     | Ch 1 | CC 7    | Value 100
```

## Build Troubleshooting

### CGO Issues
If you get `'exception' file not found` errors during installation:

```bash
# Ensure Xcode Command Line Tools are installed
xcode-select --install

# Then install with the CGO flags
CGO_CXXFLAGS="-I/Library/Developer/CommandLineTools/SDKs/MacOSX15.5.sdk/usr/include/c++/v1" go install github.com/luhring/midisnitch@latest
```

## Architecture

MIDISnitch uses the [gomidi/midi v2](https://gitlab.com/gomidi/midi/v2) library with the rtmididrv driver for cross-platform MIDI access. The rtmididrv driver requires CGO and links to the RtMidi C++ library for low-level MIDI hardware access.

## License

MIT License