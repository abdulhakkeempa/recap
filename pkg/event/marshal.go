package event

import (
	"encoding/json"
	"fmt"
)

// raw is used to peek at the "type" field before full deserialization.
type raw struct {
	Type Type `json:"type"`
}

// Marshal serializes an Event to a JSON byte slice.
// The concrete type must embed a Type field tagged as "type" — all
// event structs in this package satisfy that requirement.
func Marshal(e Event) ([]byte, error) {
	return json.Marshal(e)
}

// Unmarshal deserializes a single JSON line into the correct concrete
// Event type, dispatching on the "type" discriminator field.
func Unmarshal(data []byte) (Event, error) {
	var r raw
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("event: reading type field: %w", err)
	}

	switch r.Type {
	case TypeSessionStart:
		var e SessionStart
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("event: unmarshalling session_start: %w", err)
		}
		return e, nil

	case TypeSessionEnd:
		var e SessionEnd
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("event: unmarshalling session_end: %w", err)
		}
		return e, nil

	case TypeCommand:
		var e Command
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("event: unmarshalling command: %w", err)
		}
		return e, nil

	case TypeNote:
		var e Note
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("event: unmarshalling note: %w", err)
		}
		return e, nil

	default:
		return nil, fmt.Errorf("event: unknown type %q", r.Type)
	}
}
