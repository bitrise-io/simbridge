package ui

import (
	"context"
	"fmt"
	"time"

	"simbridge/internal/companion"
	"simbridge/internal/idb/idbpb"
)

type keyStroke struct {
	keycode uint64
	shift   bool
}

// USB HID keyboard usage codes (US layout).
// Shifted variants share the base keycode but set shift=true.
var keycodeMap = map[rune]keyStroke{
	'a': {0x04, false}, 'b': {0x05, false}, 'c': {0x06, false}, 'd': {0x07, false},
	'e': {0x08, false}, 'f': {0x09, false}, 'g': {0x0A, false}, 'h': {0x0B, false},
	'i': {0x0C, false}, 'j': {0x0D, false}, 'k': {0x0E, false}, 'l': {0x0F, false},
	'm': {0x10, false}, 'n': {0x11, false}, 'o': {0x12, false}, 'p': {0x13, false},
	'q': {0x14, false}, 'r': {0x15, false}, 's': {0x16, false}, 't': {0x17, false},
	'u': {0x18, false}, 'v': {0x19, false}, 'w': {0x1A, false}, 'x': {0x1B, false},
	'y': {0x1C, false}, 'z': {0x1D, false},

	'A': {0x04, true}, 'B': {0x05, true}, 'C': {0x06, true}, 'D': {0x07, true},
	'E': {0x08, true}, 'F': {0x09, true}, 'G': {0x0A, true}, 'H': {0x0B, true},
	'I': {0x0C, true}, 'J': {0x0D, true}, 'K': {0x0E, true}, 'L': {0x0F, true},
	'M': {0x10, true}, 'N': {0x11, true}, 'O': {0x12, true}, 'P': {0x13, true},
	'Q': {0x14, true}, 'R': {0x15, true}, 'S': {0x16, true}, 'T': {0x17, true},
	'U': {0x18, true}, 'V': {0x19, true}, 'W': {0x1A, true}, 'X': {0x1B, true},
	'Y': {0x1C, true}, 'Z': {0x1D, true},

	'1': {0x1E, false}, '2': {0x1F, false}, '3': {0x20, false}, '4': {0x21, false},
	'5': {0x22, false}, '6': {0x23, false}, '7': {0x24, false}, '8': {0x25, false},
	'9': {0x26, false}, '0': {0x27, false},

	'!': {0x1E, true}, '@': {0x1F, true}, '#': {0x20, true}, '$': {0x21, true},
	'%': {0x22, true}, '^': {0x23, true}, '&': {0x24, true}, '*': {0x25, true},
	'(': {0x26, true}, ')': {0x27, true},

	' ': {0x2C, false},
	'-': {0x2D, false}, '_': {0x2D, true},
	'=': {0x2E, false}, '+': {0x2E, true},
	'[': {0x2F, false}, '{': {0x2F, true},
	']': {0x30, false}, '}': {0x30, true},
	';': {0x33, false}, ':': {0x33, true},
	'\'': {0x34, false}, '"': {0x34, true},
	'`': {0x35, false}, '~': {0x35, true},
	',': {0x36, false}, '<': {0x36, true},
	'.': {0x37, false}, '>': {0x37, true},
	'/': {0x38, false}, '?': {0x38, true},
}

const hidKeycodeLeftShift uint64 = 0xE1

func textToStrokes(text string) ([]keyStroke, error) {
	strokes := make([]keyStroke, 0, len(text))
	for _, ch := range text {
		ks, ok := keycodeMap[ch]
		if !ok {
			return nil, fmt.Errorf("unsupported character %q", ch)
		}
		strokes = append(strokes, ks)
	}
	return strokes, nil
}

// TypeText sends keyboard HID events to type text into the currently focused element.
func TypeText(udid, text string) error {
	strokes, err := textToStrokes(text)
	if err != nil {
		return err
	}

	conn, err := companion.Connect(udid)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream, err := idbpb.NewCompanionServiceClient(conn).Hid(ctx)
	if err != nil {
		return fmt.Errorf("open hid stream: %w", err)
	}

	for _, ks := range strokes {
		if err := sendKeyStroke(stream, ks); err != nil {
			return err
		}
	}

	if _, err := stream.CloseAndRecv(); err != nil {
		return fmt.Errorf("hid close: %w", err)
	}
	return nil
}

func sendKeyStroke(stream idbpb.CompanionService_HidClient, ks keyStroke) error {
	dirs := []idbpb.HIDEvent_HIDDirection{idbpb.HIDEvent_DOWN, idbpb.HIDEvent_UP}

	if ks.shift {
		if err := sendKey(stream, hidKeycodeLeftShift, idbpb.HIDEvent_DOWN); err != nil {
			return err
		}
	}
	for _, dir := range dirs {
		if err := sendKey(stream, ks.keycode, dir); err != nil {
			return err
		}
	}
	if ks.shift {
		if err := sendKey(stream, hidKeycodeLeftShift, idbpb.HIDEvent_UP); err != nil {
			return err
		}
	}
	return nil
}

func sendKey(stream idbpb.CompanionService_HidClient, keycode uint64, dir idbpb.HIDEvent_HIDDirection) error {
	ev := &idbpb.HIDEvent{
		Event: &idbpb.HIDEvent_Press{
			Press: &idbpb.HIDEvent_HIDPress{
				Action: &idbpb.HIDEvent_HIDPressAction{
					Action: &idbpb.HIDEvent_HIDPressAction_Key{
						Key: &idbpb.HIDEvent_HIDKey{Keycode: keycode},
					},
				},
				Direction: dir,
			},
		},
	}
	if err := stream.Send(ev); err != nil {
		return fmt.Errorf("hid send: %w", err)
	}
	return nil
}
