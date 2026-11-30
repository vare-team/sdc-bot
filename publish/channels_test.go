package publish

import (
	"fmt"
	"testing"
)

func TestParseVKPostID(t *testing.T) {
	id, err := parseVKPostID([]byte(`{"response":{"post_id":42}}`))
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Fatalf("id %d", id)
	}

	_, err = parseVKPostID([]byte(`{"error":{"error_code":5,"error_msg":"auth"}}`))
	if err == nil || err.Error() != "vk 5: auth" {
		t.Fatalf("err %v", err)
	}
}

func TestIsVKLinkPhotoError(t *testing.T) {
	err := fmt.Errorf("vk 100: One of the parameters specified was missing or invalid: Violated: link_photo_sizing_rule. No photo given")
	if !isVKLinkPhotoError(err) {
		t.Fatal("expected link photo error")
	}
	if isVKLinkPhotoError(fmt.Errorf("vk 5: auth")) || isVKLinkPhotoError(nil) {
		t.Fatal("unexpected match")
	}
}

func TestParseTelegramOK(t *testing.T) {
	if err := parseTelegramOK([]byte(`{"ok":true,"result":{}}`), 200); err != nil {
		t.Fatal(err)
	}
	err := parseTelegramOK([]byte(`{"ok":false,"description":"chat not found"}`), 400)
	if err == nil || err.Error() != "chat not found" {
		t.Fatalf("err %v", err)
	}
}
