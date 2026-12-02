package cmd

import (
	"errors"
	"reflect"
	"testing"
)

func TestIsMissingApiMethodError(t *testing.T) {
	if !isMissingApiMethodError(errors.New("\nError -32601\nMethod does not exist\n")) {
		t.Fatal("expected a -32601 error to be detected as a missing API method")
	}

	if isMissingApiMethodError(errors.New("some other API error")) {
		t.Fatal("unexpectedly detected a normal error as a missing API method")
	}

	if isMissingApiMethodError(nil) {
		t.Fatal("nil should not be detected as a missing API method")
	}
}

func TestMakeResourceSnapshotQuery(t *testing.T) {
	params := typeQueryParams{
		shouldRecurse:      true,
		shouldGetUserProps: true,
	}

	query, err := makeResourceSnapshotQuery(
		[]string{"tank/ds@one", "tank/ds@two", "tank/ds"},
		[]string{"name", "name", "name"},
		[]string{"used"},
		params,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]interface{}{
		"paths":               []string{"tank/ds"},
		"recursive":           true,
		"get_user_properties": true,
		"properties":          []string{"used"},
	}
	if !reflect.DeepEqual(query, want) {
		t.Fatalf("got %#v, want %#v", query, want)
	}
}

func TestMakeResourceSnapshotQueryBareSnapshotName(t *testing.T) {
	if _, err := makeResourceSnapshotQuery(
		[]string{"snap1"},
		[]string{"snapshot_name"},
		nil,
		typeQueryParams{},
	); err == nil {
		t.Fatal("expected an error for a snapshot name without a dataset")
	}
}

func TestNormalizeResourceSnapshotResults(t *testing.T) {
	results := []map[string]interface{}{
		{"name": "tank/ds@one"},
		{"name": "tank/ds@two"},
	}

	// Explicit snapshot names should be filtered to an exact match.
	filtered := normalizeResourceSnapshotResults(results, []string{"tank/ds@one"})
	if len(filtered) != 1 {
		t.Fatalf("got %d results, want 1", len(filtered))
	}
	if filtered[0]["id"] != "tank/ds@one" {
		t.Fatalf("got id %#v, want tank/ds@one", filtered[0]["id"])
	}

	// A dataset entry should keep every snapshot and add the legacy id field.
	all := normalizeResourceSnapshotResults(results, []string{"tank/ds"})
	if len(all) != 2 {
		t.Fatalf("got %d results, want 2", len(all))
	}
	for _, result := range all {
		if _, exists := result["id"]; !exists {
			t.Fatalf("missing id on result %#v", result)
		}
	}
}
