package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"

	"github.com/Checkmarx/kics/v2/internal/tracker"
	"github.com/Checkmarx/kics/v2/pkg/detector"
	"github.com/Checkmarx/kics/v2/pkg/engine/source"
	"github.com/Checkmarx/kics/v2/pkg/model"
)

func TestDefaultVulnerabilityBuilderDescriptionID(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]interface{}
		result   map[string]interface{}
		want     string
		warnings int
	}{
		{name: "missing", want: "Undefined", warnings: 1},
		{name: "metadata", metadata: map[string]interface{}{"descriptionID": "metadata-id"}, want: "metadata-id"},
		{name: "result", result: map[string]interface{}{"descriptionID": "result-id"}, want: "result-id"},
		{
			name:     "result takes precedence over metadata",
			metadata: map[string]interface{}{"descriptionID": "metadata-id"},
			result:   map[string]interface{}{"descriptionID": "result-id"},
			want:     "result-id",
		},
		{
			name:     "override",
			metadata: map[string]interface{}{"descriptionID": "metadata-id"},
			result:   descriptionIDOverride("override-id"),
			want:     "override-id",
		},
		{
			name:     "override alone preserves fallback",
			result:   descriptionIDOverride("override-id"),
			want:     "Undefined",
			warnings: 1,
		},
		{
			name:     "null override preserves base value",
			metadata: map[string]interface{}{"descriptionID": "metadata-id"},
			result:   descriptionIDOverride(nil),
			want:     "metadata-id",
		},
		{name: "empty string", metadata: map[string]interface{}{"descriptionID": ""}, want: ""},
		{name: "null", metadata: map[string]interface{}{"descriptionID": nil}, want: "null"},
		{name: "number", metadata: map[string]interface{}{"descriptionID": 123}, want: "123"},
		{name: "boolean", metadata: map[string]interface{}{"descriptionID": false}, want: "false"},
		{name: "object", metadata: map[string]interface{}{"descriptionID": map[string]interface{}{}}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := captureDescriptionIDLogs(t)
			metadata := descriptionIDQuery(filepath.Join("queries", "Config.1"))
			for key, value := range tt.metadata {
				metadata.Metadata[key] = value
			}
			file := descriptionIDFile(model.KindJSON)
			ctx := &QueryContext{
				scanID:        "console",
				Query:         &PreparedQuery{Metadata: metadata},
				Files:         model.FileMetadatas{file}.ToMap(),
				BaseScanPaths: []string{"samples"},
			}
			for resultIndex := 0; resultIndex < 3; resultIndex++ {
				result := map[string]interface{}{
					"documentId": file.ID, "searchKey": "value",
					"keyExpectedValue": "true", "keyActualValue": "false",
				}
				for key, value := range tt.result {
					result[key] = value
				}
				vulnerability, err := DefaultVulnerabilityBuilder(ctx, &tracker.CITracker{}, result,
					detector.NewDetectLine(3), false, false, nil)
				require.NoError(t, err)
				require.Equal(t, tt.want, vulnerability.DescriptionID)
			}
			warnings := descriptionIDLogEvents(t, buffer)
			require.Len(t, warnings, tt.warnings)
			for _, warning := range warnings {
				require.Equal(t, "warn", warning.Level)
				require.Equal(t, metadata.QueryDirectory, warning.QueryDirectory)
				require.Equal(t, "console", warning.ScanID)
				require.Equal(t, "key 'descriptionID' not found in map", warning.Error)
			}
		})
	}
}

func TestDescriptionIDConcurrentWarnings(t *testing.T) {
	for _, shared := range []bool{false, true} {
		name := "standalone context"
		if shared {
			name = "contexts sharing an inspector"
		}
		t.Run(name, func(t *testing.T) {
			var buffer bytes.Buffer
			logger := zerolog.New(zerolog.SyncWriter(&buffer))
			inspector := &Inspector{}
			contexts := []*QueryContext{{Query: &PreparedQuery{Metadata: descriptionIDQuery("queries/Config.1")}}}
			if shared {
				for contextIndex := 0; contextIndex < 3; contextIndex++ {
					contexts = append(contexts, &QueryContext{Query: contexts[0].Query})
				}
				for _, ctx := range contexts {
					ctx.descriptionIDWarnings = &inspector.descriptionIDWarnings
				}
			}
			const workers = 64
			values := make([]string, workers)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for worker := 0; worker < workers; worker++ {
				wg.Add(1)
				go func(index int) {
					defer wg.Done()
					<-start
					values[index] = getDescriptionID(contexts[index%len(contexts)], "", map[string]interface{}{}, &logger)
				}(worker)
			}
			close(start)
			wg.Wait()
			for _, value := range values {
				require.Equal(t, "Undefined", value)
			}
			warnings := descriptionIDLogEvents(t, &buffer)
			require.Len(t, warnings, 1)
			require.Equal(t, "warn", warnings[0].Level)
			require.Equal(t, "queries/Config.1", warnings[0].QueryDirectory)
		})
	}
}

// Inspect creates fresh query contexts for each parser service. Exercise that wiring
// with concurrent inspections, rather than only testing a manually shared registry.
func TestInspectorDescriptionIDWarningsAcrossInspections(t *testing.T) {
	buffer := captureDescriptionIDLogs(t)
	queries := []model.QueryMetadata{
		descriptionIDQuery(filepath.Join("first", "Config.1")),
		descriptionIDQuery(filepath.Join("second", "Config.1")),
	}
	inspector := descriptionIDInspector(queries)
	inspect := func(current *Inspector, scanID string) {
		t.Helper()
		type inspectionResult struct {
			vulnerabilities []model.Vulnerability
			err             error
		}
		results := make(chan inspectionResult, 2)
		for _, kind := range []model.FileKind{model.KindJSON, model.KindYAML} {
			go func(fileKind model.FileKind) {
				files := model.FileMetadatas{descriptionIDFile(fileKind)}
				vulnerabilities, err := current.Inspect(context.Background(), scanID, files, []string{"samples"},
					[]string{"kubernetes"}, make(chan int64, len(queries)))
				results <- inspectionResult{vulnerabilities: vulnerabilities, err: err}
			}(kind)
		}
		// Drain both inspections before asserting, so a failed assertion cannot
		// restore the global logger while the other inspection is still running.
		completed := make([]inspectionResult, 0, 2)
		for resultIndex := 0; resultIndex < 2; resultIndex++ {
			completed = append(completed, <-results)
		}
		for _, result := range completed {
			require.NoError(t, result.err)
			require.Len(t, result.vulnerabilities, 3*len(queries))
			for _, vulnerability := range result.vulnerabilities {
				require.Equal(t, "Undefined", vulnerability.DescriptionID)
			}
		}
	}

	inspect(inspector, "console")
	require.Len(t, descriptionIDLogEvents(t, buffer), 2)
	inspect(inspector, "console")
	require.Len(t, descriptionIDLogEvents(t, buffer), 2, "repeated parser batches must not repeat the warning")
	inspect(inspector, "another-scan")
	require.Len(t, descriptionIDLogEvents(t, buffer), 4, "a different scan must emit its own warnings")
	inspect(descriptionIDInspector(queries), "console")
	warnings := descriptionIDLogEvents(t, buffer)
	require.Len(t, warnings, 6, "a fresh inspector must not inherit suppression for the CLI's console scan ID")
	counts := make(map[string]int)
	for _, warning := range warnings {
		require.Equal(t, "warn", warning.Level)
		counts[warning.QueryDirectory]++
	}
	for _, query := range queries {
		require.Equal(t, 3, counts[query.QueryDirectory], "same-named rules in different directories are distinct")
	}
}

func descriptionIDQuery(directory string) model.QueryMetadata {
	return model.QueryMetadata{
		Query: "Config.1", QueryDirectory: directory, Platform: "kubernetes", Aggregation: 1,
		Content: `package Cx
CxPolicy[result] {
	document := input.document[_]
	index := [0, 1, 2][_]
	result := {
		"documentId": document.id,
		"searchKey": "value",
		"searchValue": sprintf("%d", [index]),
		"keyExpectedValue": "true",
		"keyActualValue": "false"
	}
}`,
		Metadata: map[string]interface{}{
			"id": "same-query-id", "queryName": "Config.1", "severity": "HIGH",
			"descriptionUrl": "https://example.com/query", "descriptionText": "Test description",
			"category": "Access Control", "platform": "Kubernetes", "issueType": "IncorrectValue",
		},
	}
}

func descriptionIDFile(kind model.FileKind) model.FileMetadata {
	data := `{"value": false}`
	return model.FileMetadata{
		ID: "test-file", Kind: kind, FilePath: filepath.Join("samples", "sample.json"),
		Document:         model.Document{"value": false},
		LineInfoDocument: model.Document{"value": false},
		OriginalData:     data, LinesOriginalData: &[]string{data},
	}
}

func descriptionIDInspector(queries []model.QueryMetadata) *Inspector {
	return &Inspector{
		QueryLoader: &QueryLoader{
			QueriesMetadata: queries,
			commonLibrary:   source.RegoLibraries{LibraryCode: "package generic.common", LibraryInputData: "{}"},
			platformLibraries: map[string]source.RegoLibraries{
				"kubernetes": {LibraryCode: "package generic.kubernetes", LibraryInputData: "{}"},
			},
		},
		vb: DefaultVulnerabilityBuilder, tracker: &tracker.CITracker{}, detector: detector.NewDetectLine(3),
		queryExecTimeout: 10 * time.Second, numWorkers: 2,
		failedQueries: make(map[string]error), excludeResults: make(map[string]bool),
	}
}

func descriptionIDOverride(value interface{}) map[string]interface{} {
	return map[string]interface{}{
		"overrideKey": "custom",
		"override": map[string]interface{}{
			"custom": map[string]interface{}{"descriptionID": value},
		},
	}
}

func captureDescriptionIDLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	original := log.Logger
	log.Logger = zerolog.New(zerolog.SyncWriter(&buffer))
	t.Cleanup(func() { log.Logger = original })
	return &buffer
}

type descriptionIDLogEvent struct {
	Level          string `json:"level"`
	Message        string `json:"message"`
	Error          string `json:"error"`
	QueryDirectory string `json:"queryDirectory"`
	ScanID         string `json:"scanID"`
}

func descriptionIDLogEvents(t *testing.T, buffer *bytes.Buffer) []descriptionIDLogEvent {
	t.Helper()
	var events []descriptionIDLogEvent
	scanner := bufio.NewScanner(bytes.NewReader(buffer.Bytes()))
	for scanner.Scan() {
		var event descriptionIDLogEvent
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &event))
		if strings.Contains(event.Message, "failed to detect descriptionID") {
			events = append(events, event)
		}
	}
	require.NoError(t, scanner.Err())
	return events
}
