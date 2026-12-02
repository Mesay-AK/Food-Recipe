package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestInvalidMatchesSentinelAndCarriesDetail(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", Invalid("title is required (max %d)", 150))
	if !errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrInvalidImage) {
		t.Fatal("wrong kind")
	}
	if Detail(err) != "title is required (max 150)" {
		t.Fatalf("detail %q", Detail(err))
	}
	if !errors.Is(InvalidImage("bad"), ErrInvalidImage) {
		t.Fatal("image kind")
	}
	if Detail(ErrNotFound) != "" {
		t.Fatal("bare sentinels have no client-safe detail")
	}
}
