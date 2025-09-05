package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv"
)

func main() {
	portFlag := flag.Int("port", -1, "MIDI input port number to listen on")
	flag.Parse()

	defer midi.CloseDriver()

	inPorts := midi.GetInPorts()
	if len(inPorts) == 0 {
		log.Fatalf("no MIDI input ports found")
	}

	if *portFlag == -1 {
		fmt.Println("Available MIDI input ports:")
		for i, port := range inPorts {
			fmt.Printf("  [%d] %s\n", i, port)
		}
		fmt.Println("\nSpecify a port number with the -port flag.")
		os.Exit(1)
	}

	if *portFlag < 0 || *portFlag >= len(inPorts) {
		log.Fatalf("invalid port number: %d", *portFlag)
	}

	inPort := inPorts[*portFlag]
	portName := inPort.String()
	fmt.Printf("Listening on MIDI port: [%s]...\n", portName)

	stop, err := midi.ListenTo(inPort, func(msg midi.Message, timestampms int32) {
		// Skip realtime messages like clock
		if msg.Is(midi.RealTimeMsg) {
			return
		}

		raw := msg.Bytes()
		rawHex := strings.ToUpper(hex.EncodeToString(raw))
		hexParts := splitHex(rawHex)

		fmt.Printf("[%s]  %-9s | %s\n", portName, strings.Join(hexParts, " "), decodeMessage(msg))
	})

	if err != nil {
		log.Fatalf("error while listening to MIDI: %v", err)
	}

	defer stop()
	
	// Keep the program running
	select {}
}

func splitHex(s string) []string {
	var out []string
	for i := 0; i < len(s); i += 2 {
		out = append(out, s[i:i+2])
	}
	return out
}

func decodeMessage(msg midi.Message) string {
	var ch, key, vel, controller, value, program, pressure uint8
	var pitchbend int16
	var pitchbendRaw uint16

	switch {
	case msg.GetNoteStart(&ch, &key, &vel):
		return fmt.Sprintf("Note On     | Ch %d | Note %-3s | Velocity %d", ch+1, midi.Note(key), vel)
	case msg.GetNoteEnd(&ch, &key):
		return fmt.Sprintf("Note Off    | Ch %d | Note %-3s", ch+1, midi.Note(key))
	case msg.GetControlChange(&ch, &controller, &value):
		return fmt.Sprintf("Control     | Ch %d | CC %-3d  | Value %d", ch+1, controller, value)
	case msg.GetProgramChange(&ch, &program):
		return fmt.Sprintf("Program     | Ch %d | Patch #%d", ch+1, program)
	case msg.GetPolyAfterTouch(&ch, &key, &pressure):
		return fmt.Sprintf("Aftertouch  | Ch %d | Note %-3s | Pressure %d", ch+1, midi.Note(key), pressure)
	case msg.GetPitchBend(&ch, &pitchbend, &pitchbendRaw):
		return fmt.Sprintf("Pitch Bend  | Ch %d | Value %d", ch+1, pitchbend)
	case msg.GetAfterTouch(&ch, &pressure):
		return fmt.Sprintf("Ch Pressure | Ch %d | Pressure %d", ch+1, pressure)
	default:
		return fmt.Sprintf("Unknown     | %s", msg)
	}
}
