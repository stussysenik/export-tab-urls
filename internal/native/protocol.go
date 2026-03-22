package native

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// Read reads a single native messaging message from r.
// Format: 4-byte little-endian uint32 length + JSON payload.
func Read(r io.Reader) (json.RawMessage, error) {
	var length uint32
	if err := binary.Read(r, binary.LittleEndian, &length); err != nil {
		return nil, err
	}

	if length == 0 {
		return nil, fmt.Errorf("empty message")
	}

	// Chrome enforces a 1MB inbound limit.
	if length > 1024*1024 {
		return nil, fmt.Errorf("message too large: %d bytes", length)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("reading message body: %w", err)
	}

	return json.RawMessage(data), nil
}

// Write writes a single native messaging message to w.
func Write(w io.Writer, msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshaling response: %w", err)
	}

	// Chrome enforces a 1MB outbound limit.
	if len(data) > 1024*1024 {
		return fmt.Errorf("response too large: %d bytes", len(data))
	}

	length := uint32(len(data))
	if err := binary.Write(w, binary.LittleEndian, length); err != nil {
		return fmt.Errorf("writing length: %w", err)
	}

	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("writing body: %w", err)
	}

	return nil
}
