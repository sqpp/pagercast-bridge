package radio

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"pagerbridge/internal/core"
)

func TestRadioFrameFromMessage_metadataJSONString(t *testing.T) {
	want := []byte{0xab, 0xcd, 0x01}
	b64 := base64.StdEncoding.EncodeToString(want)
	meta := map[string]interface{}{
		"transport": "pocsag",
		"pocsag": map[string]interface{}{
			"packet_base64": b64,
		},
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	msg := core.Message{
		Text: "hello",
		Raw: map[string]interface{}{
			"metadata": string(metaJSON),
		},
	}
	got, err := RadioFrameFromMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("got %x want %x", got, want)
	}
}

func TestRadioFrameFromMessage_ErrNoPacket(t *testing.T) {
	msg := core.Message{Raw: map[string]interface{}{"metadata": "{}"}}
	_, err := RadioFrameFromMessage(msg)
	if !errors.Is(err, ErrNoPOCSAGPacket) {
		t.Fatalf("expected ErrNoPOCSAGPacket, got %v", err)
	}
}
