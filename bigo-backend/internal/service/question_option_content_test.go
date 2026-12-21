package service

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestOptionNormalizationPreservesVertexNames(t *testing.T) {
	for _, options := range [][]string{
		{"e、c", "e、a", "b、c", "b、a"},
		{"a、c", "b、d", "d、f", "f、g"},
		{"A、B", "B、C", "C、D", "D、A"},
	} {
		if actual := cleanOptionList(options); !reflect.DeepEqual(actual, options) {
			t.Errorf("vertex names are option contents, not labels: got %#v, want %#v", actual, options)
		}
		encoded, _ := json.Marshal(options)
		if actual := parseOptionsFromDB(string(encoded)); !reflect.DeepEqual(actual, options) {
			t.Errorf("stored options changed when read: got %#v, want %#v", actual, options)
		}
	}
}

func TestOptionNormalizationIsIdempotentForLabelledVertexNames(t *testing.T) {
	input := []string{"A. e、c", "B. e、a", "C. b、c", "D. b、a"}
	want := []string{"e、c", "e、a", "b、c", "b、a"}
	first := cleanOptionList(input)
	second := cleanOptionList(first)
	if !reflect.DeepEqual(first, want) || !reflect.DeepEqual(second, want) {
		t.Fatalf("reading/exporting must not strip a vertex after removing the real label: first=%#v second=%#v", first, second)
	}
}
