package domain

import (
	"encoding/json/v2"
	"reflect"
	"testing"
)

func TestStreamEvent(t *testing.T) {
	t.Run("should_name_the_event_after_its_data_when_a_stream_event_is_made", func(t *testing.T) {
		tests := []struct {
			data StreamData
			want StreamEventName
		}{
			{snapshotSamples()["two_tasks"], "snapshot"},
			{repoSamples()["registered"], "repo"},
			{taskCardSamples()["agent_attached"], "task"},
			{keepAliveSamples()["sent"], "keep_alive"},
		}
		for _, tt := range tests {
			event := NewStreamEvent(tt.data)
			if event.Name() != tt.want {
				t.Errorf("%T has the event name %q, want %q", tt.data, event.Name(), tt.want)
			}
			if !reflect.DeepEqual(event.Data(), tt.data) {
				t.Errorf("%s carries %+v, want %+v", tt.want, event.Data(), tt.data)
			}
		}
	})
	t.Run("should_refuse_to_encode_when_the_event_itself_is_marshalled", func(t *testing.T) {
		event := NewStreamEvent(keepAliveSamples()["sent"])
		if text, err := json.Marshal(event); err == nil {
			t.Errorf("encoded = %s, want an error: only the data is JSON", text)
		}
	})
}

func TestErrorTypes(t *testing.T) {
	t.Run("should_give_code_and_message_when_an_error_with_extra_members_is_read_as_the_envelope", func(t *testing.T) {
		tooLarge := payloadTooLargeErrorSamples()["over_the_route_limit"]
		var envelope ErrorEnvelope
		if err := json.Unmarshal([]byte(encode(t, tooLarge)), &envelope); err != nil {
			t.Fatal(err)
		}
		if want := (ErrorEnvelope{Error: "PAYLOAD_TOO_LARGE", Message: tooLarge.Message}); envelope != want {
			t.Errorf("envelope = %+v, want %+v", envelope, want)
		}
	})
}
