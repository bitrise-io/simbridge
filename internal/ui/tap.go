package ui

import (
	"context"
	"fmt"
	"time"

	"simbridge/internal/companion"
	"simbridge/internal/idb/idbpb"
)

// PressButton sends a button-down + button-up event for a hardware button.
func PressButton(udid string, button idbpb.HIDEvent_HIDButtonType) error {
	conn, err := companion.Connect(udid)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := idbpb.NewCompanionServiceClient(conn).Hid(ctx)
	if err != nil {
		return fmt.Errorf("open hid stream: %w", err)
	}

	for _, dir := range []idbpb.HIDEvent_HIDDirection{
		idbpb.HIDEvent_DOWN,
		idbpb.HIDEvent_UP,
	} {
		ev := &idbpb.HIDEvent{
			Event: &idbpb.HIDEvent_Press{
				Press: &idbpb.HIDEvent_HIDPress{
					Action: &idbpb.HIDEvent_HIDPressAction{
						Action: &idbpb.HIDEvent_HIDPressAction_Button{
							Button: &idbpb.HIDEvent_HIDButton{Button: button},
						},
					},
					Direction: dir,
				},
			},
		}
		if err := stream.Send(ev); err != nil {
			return fmt.Errorf("hid send: %w", err)
		}
	}

	if _, err := stream.CloseAndRecv(); err != nil {
		return fmt.Errorf("hid close: %w", err)
	}
	return nil
}

// Tap sends a touch-down + touch-up at the given coordinates via idb_companion's HID gRPC stream.
func Tap(udid string, x, y float64) error {
	conn, err := companion.Connect(udid)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := idbpb.NewCompanionServiceClient(conn).Hid(ctx)
	if err != nil {
		return fmt.Errorf("open hid stream: %w", err)
	}

	point := &idbpb.Point{X: x, Y: y}
	for _, dir := range []idbpb.HIDEvent_HIDDirection{
		idbpb.HIDEvent_DOWN,
		idbpb.HIDEvent_UP,
	} {
		ev := &idbpb.HIDEvent{
			Event: &idbpb.HIDEvent_Press{
				Press: &idbpb.HIDEvent_HIDPress{
					Action: &idbpb.HIDEvent_HIDPressAction{
						Action: &idbpb.HIDEvent_HIDPressAction_Touch{
							Touch: &idbpb.HIDEvent_HIDTouch{Point: point},
						},
					},
					Direction: dir,
				},
			},
		}
		if err := stream.Send(ev); err != nil {
			return fmt.Errorf("hid send: %w", err)
		}
	}

	if _, err := stream.CloseAndRecv(); err != nil {
		return fmt.Errorf("hid close: %w", err)
	}
	return nil
}
