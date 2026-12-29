package main_generate

import (
	"context"
	"testing"

	"github.com/daffadon/fndn/internal/domain"
)

func TestRunHeadlessRejectsUnknownValue(t *testing.T) {
	err := RunHeadless(context.Background(), domain.GeneratorFramework, "Framework", domain.FrameworkOptions(), "bogus")
	if err == nil {
		t.Fatal("expected error for unknown value")
	}
}
