package auth

import (
	"errors"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	id, err := NewUserID()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(Encode(id))
	if err != nil || got != id {
		t.Fatalf("Decode(Encode(%q)) = %q, %v", id, got, err)
	}
}

func TestDecodeErrors(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  error
	}{
		{"empty", "", ErrMalformed},
		{"no colon", "abc", ErrMalformed},
		{"empty id", ":sig", ErrMalformed},
		{"empty signature", "abc:", ErrMalformed},
		{"wrong signature", "abc:deadbeef", ErrBadSignature},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Decode(tt.value); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTamperedID(t *testing.T) {
	v := Encode("user1")
	tampered := "user2" + v[len("user1"):]
	if _, err := Decode(tampered); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("expected ErrBadSignature, got %v", err)
	}
}
