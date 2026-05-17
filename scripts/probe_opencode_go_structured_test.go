package main

import (
	"encoding/json"
	"testing"
)

func TestNewKimiControlVariantsBuildsExpectedRequestShapes(t *testing.T) {
	variants := newKimiControlVariants("kimi-k2.6", true)
	if len(variants) != 8 {
		t.Fatalf("variant count = %d, want 8", len(variants))
	}

	byName := map[string]map[string]interface{}{}
	for _, variant := range variants {
		body, ok := variant.Body.(map[string]interface{})
		if !ok {
			t.Fatalf("%s body = %T, want map[string]interface{}", variant.Name, variant.Body)
		}
		byName[variant.Name] = body
	}

	if _, ok := byName["current"]["temperature"]; !ok {
		t.Fatal("current variant should include temperature")
	}
	if _, ok := byName["omit_temperature"]["temperature"]; ok {
		t.Fatal("omit_temperature variant should omit temperature")
	}
	if _, ok := byName["max_completion_tokens_only"]["max_tokens"]; ok {
		t.Fatal("max_completion_tokens_only variant should omit max_tokens")
	}
	if got := byName["max_completion_tokens_only"]["max_completion_tokens"]; got != 2200 {
		t.Fatalf("max_completion_tokens = %#v, want 2200", got)
	}
	if got := byName["thinking_disabled"]["thinking"]; got == nil {
		t.Fatal("thinking_disabled variant should include thinking control")
	}
}

func TestNewKimiControlVariantsMarshalJSON(t *testing.T) {
	for _, variant := range newKimiControlVariants("kimi-k2.6", true) {
		if _, err := json.Marshal(variant.Body); err != nil {
			t.Fatalf("%s did not marshal: %v", variant.Name, err)
		}
	}
}

func TestFilterChatControlVariants(t *testing.T) {
	variants := []chatControlVariant{
		{Name: "current"},
		{Name: "omit_temperature"},
		{Name: "thinking_disabled"},
	}

	filtered := filterChatControlVariants(variants, "current,thinking_disabled")
	if len(filtered) != 2 {
		t.Fatalf("filtered count = %d, want 2", len(filtered))
	}
	if filtered[0].Name != "current" || filtered[1].Name != "thinking_disabled" {
		t.Fatalf("filtered variants = %#v", filtered)
	}
}
