// Package msgprotocol provides message types and serialization for multi-agent collaboration.
package msgprotocol

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Serializer handles message serialization and deserialization
type Serializer struct {
	// PrettyPrint enables pretty-printed JSON output
	PrettyPrint bool
}

// NewSerializer creates a new Serializer
func NewSerializer() *Serializer {
	return &Serializer{
		PrettyPrint: false,
	}
}

// Marshal serializes a message to JSON bytes
func (s *Serializer) Marshal(msg interface{}) ([]byte, error) {
	if s.PrettyPrint {
		return json.MarshalIndent(msg, "", "  ")
	}
	return json.Marshal(msg)
}

// Unmarshal deserializes JSON bytes to a message
func (s *Serializer) Unmarshal(data []byte) (map[string]interface{}, error) {
	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}
	return msg, nil
}

// MarshalToString serializes a message to a JSON string
func (s *Serializer) MarshalToString(msg interface{}) (string, error) {
	data, err := s.Marshal(msg)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// UnmarshalFromString deserializes a JSON string to a message
func (s *Serializer) UnmarshalFromString(data string) (map[string]interface{}, error) {
	return s.Unmarshal([]byte(data))
}

// Encode serializes a message to a writer
func (s *Serializer) Encode(msg interface{}) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	if err := encoder.Encode(msg); err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}
	return buf.Bytes(), nil
}

// Decode deserializes JSON from a reader
func (s *Serializer) Decode(data []byte) (map[string]interface{}, error) {
	return s.Unmarshal(data)
}

// MarshalTaskAssign serializes a TaskAssign message
func (s *Serializer) MarshalTaskAssign(msg TaskAssign) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalTaskAssign deserializes JSON to a TaskAssign message
func (s *Serializer) UnmarshalTaskAssign(data []byte) (*TaskAssign, error) {
	var msg TaskAssign
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TaskAssign: %w", err)
	}
	return &msg, nil
}

// MarshalTaskProgress serializes a TaskProgress message
func (s *Serializer) MarshalTaskProgress(msg TaskProgress) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalTaskProgress deserializes JSON to a TaskProgress message
func (s *Serializer) UnmarshalTaskProgress(data []byte) (*TaskProgress, error) {
	var msg TaskProgress
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TaskProgress: %w", err)
	}
	return &msg, nil
}

// MarshalTaskComplete serializes a TaskComplete message
func (s *Serializer) MarshalTaskComplete(msg TaskComplete) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalTaskComplete deserializes JSON to a TaskComplete message
func (s *Serializer) UnmarshalTaskComplete(data []byte) (*TaskComplete, error) {
	var msg TaskComplete
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TaskComplete: %w", err)
	}
	return &msg, nil
}

// MarshalTaskFail serializes a TaskFail message
func (s *Serializer) MarshalTaskFail(msg TaskFail) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalTaskFail deserializes JSON to a TaskFail message
func (s *Serializer) UnmarshalTaskFail(data []byte) (*TaskFail, error) {
	var msg TaskFail
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TaskFail: %w", err)
	}
	return &msg, nil
}

// MarshalRegister serializes a Register message
func (s *Serializer) MarshalRegister(msg Register) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalRegister deserializes JSON to a Register message
func (s *Serializer) UnmarshalRegister(data []byte) (*Register, error) {
	var msg Register
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Register: %w", err)
	}
	return &msg, nil
}

// MarshalHeartbeat serializes a Heartbeat message
func (s *Serializer) MarshalHeartbeat(msg Heartbeat) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalHeartbeat deserializes JSON to a Heartbeat message
func (s *Serializer) UnmarshalHeartbeat(data []byte) (*Heartbeat, error) {
	var msg Heartbeat
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Heartbeat: %w", err)
	}
	return &msg, nil
}

// MarshalStatusUpdate serializes a StatusUpdate message
func (s *Serializer) MarshalStatusUpdate(msg StatusUpdate) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalStatusUpdate deserializes JSON to a StatusUpdate message
func (s *Serializer) UnmarshalStatusUpdate(data []byte) (*StatusUpdate, error) {
	var msg StatusUpdate
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal StatusUpdate: %w", err)
	}
	return &msg, nil
}

// MarshalResponse serializes a Response message
func (s *Serializer) MarshalResponse(msg Response) ([]byte, error) {
	return s.Marshal(msg)
}

// UnmarshalResponse deserializes JSON to a Response message
func (s *Serializer) UnmarshalResponse(data []byte) (*Response, error) {
	var msg Response
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Response: %w", err)
	}
	return &msg, nil
}

// Global serializer instance
var defaultSerializer = NewSerializer()

// Marshal is a convenience function using the default serializer
func Marshal(msg interface{}) ([]byte, error) {
	return defaultSerializer.Marshal(msg)
}

// Unmarshal is a convenience function using the default serializer
func Unmarshal(data []byte) (map[string]interface{}, error) {
	return defaultSerializer.Unmarshal(data)
}

// MarshalToString is a convenience function using the default serializer
func MarshalToString(msg interface{}) (string, error) {
	return defaultSerializer.MarshalToString(msg)
}

// UnmarshalFromString is a convenience function using the default serializer
func UnmarshalFromString(data string) (map[string]interface{}, error) {
	return defaultSerializer.UnmarshalFromString(data)
}
