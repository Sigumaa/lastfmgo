package lastfm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOneOrManyUnmarshalJSONShouldDecodeArray(t *testing.T) {
	t.Parallel()

	var got OneOrMany[Tag]
	if err := json.Unmarshal([]byte(`[{"name":"rock"},{"name":"pop"}]`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("unexpected length: got=%d want=2", len(got))
	}
	if got[0].Name != "rock" || got[1].Name != "pop" {
		t.Fatalf("unexpected values: %+v", got)
	}
}

func TestOneOrManyUnmarshalJSONShouldDecodeSingleObject(t *testing.T) {
	t.Parallel()

	var got OneOrMany[Tag]
	if err := json.Unmarshal([]byte(`{"name":"rock"}`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("unexpected length: got=%d want=1", len(got))
	}
	if got[0].Name != "rock" {
		t.Fatalf("unexpected value: %+v", got[0])
	}
}

func TestOneOrManyUnmarshalJSONShouldDecodeNull(t *testing.T) {
	t.Parallel()

	got := OneOrMany[Tag]{{Name: "initial"}}
	if err := json.Unmarshal([]byte(`null`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil slice, got=%+v", got)
	}
}

func TestStreamableUnmarshalJSONShouldDecodeString(t *testing.T) {
	t.Parallel()

	var got Streamable
	if err := json.Unmarshal([]byte(`"0"`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Text != "0" {
		t.Fatalf("unexpected text: got=%q want=%q", got.Text, "0")
	}
	if got.FullTrack != "" {
		t.Fatalf("unexpected fulltrack: got=%q want=%q", got.FullTrack, "")
	}
}

func TestStreamableUnmarshalJSONShouldDecodeObject(t *testing.T) {
	t.Parallel()

	var got Streamable
	if err := json.Unmarshal([]byte(`{"#text":"1","fulltrack":"0"}`), &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Text != "1" {
		t.Fatalf("unexpected text: got=%q want=%q", got.Text, "1")
	}
	if got.FullTrack != "0" {
		t.Fatalf("unexpected fulltrack: got=%q want=%q", got.FullTrack, "0")
	}
}

func TestOneOrManyUnmarshalJSONShouldReturnErrorForInvalidJSON(t *testing.T) {
	t.Parallel()

	var got OneOrMany[Tag]
	err := json.Unmarshal([]byte(`123`), &got)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "unmarshal one or many") {
		t.Fatalf("unexpected error: %v", err)
	}
}
