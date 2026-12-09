package main

import (
	"bytes"
	jsonv1 "encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"chatwright.dev/runtime/arena"
	"chatwright.dev/runtime/scenario"
	"chatwright.dev/sdk"
)

func TestCLIJSONLegacyCompatibility(t *testing.T) {
	t.Run("writeVersionJSON", func(t *testing.T) {
		var got bytes.Buffer
		if err := writeVersionJSON(&got); err != nil {
			t.Fatalf("writeVersionJSON: %v", err)
		}
		var vj versionJSON
		if err := jsonv1.Unmarshal(got.Bytes(), &vj); err != nil {
			t.Fatalf("legacy unmarshal versionJSON: %v", err)
		}
		var want bytes.Buffer
		enc := jsonv1.NewEncoder(&want)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(vj); err != nil {
			t.Fatalf("legacy encode versionJSON: %v", err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("versionJSON bytes changed:\ngot:  %s\nwant: %s", got.String(), want.String())
		}
	})

	t.Run("writeRunJSONResult", func(t *testing.T) {
		res := runJSONResult{
			DocumentID:     "doc<1>&",
			PartStatus:     "completed",
			Verdict:        "verified",
			Detail:         "<ok>&done",
			ActorCacheMiss: false,
			Interrupted:    false,
			DurationMS:     42,
			Usage:          sdk.AggregateUsage{InputTokens: 3, OutputTokens: 4, CallCount: 1},
			Warnings:       []scenario.Issue{},
		}
		var got bytes.Buffer
		if err := writeRunJSONResult(&got, res); err != nil {
			t.Fatalf("writeRunJSONResult: %v", err)
		}
		var want bytes.Buffer
		enc := jsonv1.NewEncoder(&want)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			t.Fatalf("legacy encode runJSONResult: %v", err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("runJSONResult bytes changed:\ngot:  %s\nwant: %s", got.String(), want.String())
		}
	})

	t.Run("arenaResultsRoundTrip", func(t *testing.T) {
		dir := t.TempDir()
		results := arena.Results{
			Scenario: arena.ScenarioInfo{ID: "s<1>&", Version: "1", Title: "Test & Verify"},
			Environment: arena.Environment{
				OS: "linux", Arch: "amd64", GoVersion: "go1.27.0",
				Date: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC),
			},
			Models: []arena.ModelResult{
				{
					Spec: arena.ProviderSpec{Kind: "openai-compat", BaseURL: "http://127.0.0.1:1", Model: "m"},
					Cells: []arena.CellResult{
						{
							Repeat:       1,
							Wall:         time.Second,
							ActionCounts: map[string]int{"z": 1, "a": 2},
							Latencies:    []time.Duration{500 * time.Millisecond},
						},
					},
				},
			},
		}
		if err := writeArenaOutputs(dir, results); err != nil {
			t.Fatalf("writeArenaOutputs: %v", err)
		}
		gotBytes, err := os.ReadFile(filepath.Join(dir, resultsFileName))
		if err != nil {
			t.Fatalf("ReadFile(results.json): %v", err)
		}
		wantBytes, err := jsonv1.MarshalIndent(toResultsDoc(results), "", "  ")
		if err != nil {
			t.Fatalf("legacy marshal resultsDoc: %v", err)
		}
		wantBytes = append(wantBytes, '\n')
		if !bytes.Equal(gotBytes, wantBytes) {
			t.Fatalf("results.json bytes changed:\ngot:  %s\nwant: %s", gotBytes, wantBytes)
		}
		parsed, warnings, err := readArenaResults(dir)
		if err != nil || len(warnings) != 0 {
			t.Fatalf("readArenaResults: err=%v warnings=%v", err, warnings)
		}
		if !reflect.DeepEqual(parsed.Models[0].Cells[0].ActionCounts, results.Models[0].Cells[0].ActionCounts) {
			t.Fatalf("action counts mismatch: got %v, want %v", parsed.Models[0].Cells[0].ActionCounts, results.Models[0].Cells[0].ActionCounts)
		}
	})
}
