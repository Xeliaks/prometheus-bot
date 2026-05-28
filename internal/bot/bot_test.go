package bot

import (
	"os"
	"strings"
	"testing"
)

func TestBookInfoNotEmpty(t *testing.T) {
	if bookInfo == "" {
		t.Fatal("bookInfo must not be empty")
	}
}

func TestBookInfoContainsTitle(t *testing.T) {
	if !strings.Contains(bookInfo, "The Pragmatic Programmer") {
		t.Error("bookInfo must contain the book title")
	}
}

func TestBookInfoContainsAuthors(t *testing.T) {
	if !strings.Contains(bookInfo, "David Thomas") || !strings.Contains(bookInfo, "Andrew Hunt") {
		t.Error("bookInfo must contain the authors")
	}
}

func TestBookInfoContainsYear(t *testing.T) {
	if !strings.Contains(bookInfo, "1999") {
		t.Error("bookInfo must contain the publication year")
	}
}

func TestNewBotFailsWithoutToken(t *testing.T) {
	original := os.Getenv("TELE_TOKEN")
	os.Setenv("TELE_TOKEN", "")
	defer os.Setenv("TELE_TOKEN", original)

	_, err := New()
	if err == nil {
		t.Error("New() must return an error when TELE_TOKEN is empty")
	}
}
