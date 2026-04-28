package radio

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"pagerbridge/internal/core"
)

// ErrNoPOCSAGPacket means the message has no decodable metadata.pocsag.packet_base64.
var ErrNoPOCSAGPacket = errors.New("no POCSAG packet_base64 in message metadata")

// PocsagSummary is metadata.pocsag (and transport) for CLI logging.
type PocsagSummary struct {
	HasPocsagBlock  bool
	Transport       string
	RIC             uint32
	Baud            int
	Function        int
	FunctionName    string
	PacketBytes     int
	PacketBase64Len int
}

// PocsagSummaryFromMessage parses message.metadata for POCSAG fields (no Base64 decode).
func PocsagSummaryFromMessage(msg core.Message) PocsagSummary {
	var s PocsagSummary
	meta := extractMetadataObject(msg.Raw)
	if meta == nil {
		return s
	}
	if t, ok := meta["transport"].(string); ok {
		s.Transport = t
	}
	block := extractPocsagBlock(meta)
	if block == nil {
		return s
	}
	s.HasPocsagBlock = true
	s.RIC = uintFromJSON(block["ric"])
	s.Baud = intFromJSON(block["baud"])
	s.Function = intFromJSON(block["function"])
	if name, ok := block["function_name"].(string); ok {
		s.FunctionName = name
	}
	s.PacketBytes = intFromJSON(block["packet_bytes"])
	if b64, ok := block["packet_base64"].(string); ok {
		s.PacketBase64Len = len(strings.TrimSpace(b64))
	}
	return s
}

// RadioFrameFromMessage returns raw POCSAG frame bytes from message.metadata.pocsag.packet_base64
// (PagerCast buildPocsagMetadataJSON). Federation payloads may carry metadata as a JSON string.
func RadioFrameFromMessage(msg core.Message) ([]byte, error) {
	meta := extractMetadataObject(msg.Raw)
	if meta == nil {
		return nil, fmt.Errorf("%w: missing metadata", ErrNoPOCSAGPacket)
	}
	if tr, _ := meta["transport"].(string); tr != "" && tr != "pocsag" {
		return nil, fmt.Errorf("%w: transport %q", ErrNoPOCSAGPacket, tr)
	}
	block := extractPocsagBlock(meta)
	if block == nil {
		return nil, fmt.Errorf("%w: missing pocsag object", ErrNoPOCSAGPacket)
	}
	return decodePacketBase64(block)
}

func decodePacketBase64(block map[string]interface{}) ([]byte, error) {
	b64, ok := block["packet_base64"].(string)
	if !ok {
		return nil, fmt.Errorf("%w: packet_base64 not a string", ErrNoPOCSAGPacket)
	}
	b64 = strings.TrimSpace(b64)
	if b64 == "" {
		return nil, fmt.Errorf("%w: empty packet_base64", ErrNoPOCSAGPacket)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("packet_base64 decode: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("packet_base64 decoded to empty frame")
	}
	return raw, nil
}

func intFromJSON(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case json.Number:
		n, _ := strconv.Atoi(string(t))
		return n
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(t))
		return n
	default:
		return 0
	}
}

func uintFromJSON(v any) uint32 {
	switch t := v.(type) {
	case float64:
		return uint32(t)
	case int:
		return uint32(t)
	case int64:
		return uint32(t)
	case json.Number:
		n, _ := strconv.ParseUint(string(t), 10, 32)
		return uint32(n)
	case string:
		n, _ := strconv.ParseUint(strings.TrimSpace(t), 10, 32)
		return uint32(n)
	default:
		return 0
	}
}

func extractMetadataObject(raw map[string]interface{}) map[string]interface{} {
	if raw == nil {
		return nil
	}
	v, ok := raw["metadata"]
	if !ok || v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return nil
		}
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return nil
		}
		return m
	case map[string]interface{}:
		return t
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return nil
		}
		var m map[string]interface{}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil
		}
		return m
	}
}

// PocsagTypeShort returns a fixed banner tag: "A1" for alphanumeric (letters+digits text),
// "1" for numeric-only style traffic; other modes get a short fallback.
func PocsagTypeShort(sum PocsagSummary) string {
	if !sum.HasPocsagBlock {
		return ""
	}
	fn := sum.Function
	name := strings.ToLower(strings.TrimSpace(sum.FunctionName))
	switch {
	case name != "" && strings.Contains(name, "alpha"):
		return "A1"
	case name != "" && strings.Contains(name, "numeric"):
		return "1"
	case name != "" && strings.Contains(name, "tone"):
		return "T"
	default:
		// Common POCSAG function values (PagerCast-style metadata): 3 = alphanumeric, 1 = numeric.
		switch fn {
		case 3:
			return "A1"
		case 1:
			return "1"
		default:
			return "?"
		}
	}
}

func extractPocsagBlock(meta map[string]interface{}) map[string]interface{} {
	if meta == nil {
		return nil
	}
	v, ok := meta["pocsag"]
	if !ok || v == nil {
		return nil
	}
	switch t := v.(type) {
	case map[string]interface{}:
		return t
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return nil
		}
		var m map[string]interface{}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil
		}
		return m
	}
}
