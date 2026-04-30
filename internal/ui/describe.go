package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"simbridge/internal/companion"
	"simbridge/internal/idb/idbpb"
)

// DescribeAll returns the current accessibility tree via idb_companion's gRPC API.
func DescribeAll(udid string) ([]Element, error) {
	conn, err := companion.Connect(udid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	resp, err := idbpb.NewCompanionServiceClient(conn).AccessibilityInfo(ctx, &idbpb.AccessibilityInfoRequest{
		Format: idbpb.AccessibilityInfoRequest_LEGACY,
	})
	if err != nil {
		return nil, fmt.Errorf("accessibility_info: %w", err)
	}

	var elements []Element
	if err := json.Unmarshal([]byte(resp.Json), &elements); err != nil {
		return nil, fmt.Errorf("parse accessibility JSON: %w\nraw: %.200s", err, resp.Json)
	}
	return elements, nil
}

// Flatten filters the flat element list returned by idb, dropping structural
// containers and unlabelled elements that aren't useful for interaction.
func Flatten(elements []Element) []Element {
	result := make([]Element, 0, len(elements))
	for _, e := range elements {
		if structuralTypes[e.Type] {
			continue
		}
		if e.DisplayLabel() == "" {
			continue
		}
		result = append(result, e)
	}
	return result
}

// structuralTypes are container nodes with no direct interactive or informational value.
var structuralTypes = map[string]bool{
	"Application": true,
	"Window":      true,
	"Other":       true,
	"Group":       true,
	"ScrollView":  true,
}
