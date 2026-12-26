package main

import (
	"encoding/json/v2"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

// TestTypeFreeForms gives a free-form object freeForms names its shape, a map or a struct, and fails where that object
// is typed upstream.
func TestTypeFreeForms(t *testing.T) {
	t.Parallel()

	load := func(storageURLs string) *openapi.Document {
		var doc openapi.Document
		if err := json.Unmarshal([]byte(`{
			"openapi": "3.1.0", "info": {"title": "t", "version": "1"},
			"components": {"schemas": {
				"GetTilesProResponse": {"type": "object", "properties": {
					"storage_urls": `+storageURLs+`,
					"tile_rules": {"anyOf": [{"type": "object", "additionalProperties": true}, {"type": "null"}]}
				}},
				"BackgroundJobResponse": {"type": "object", "properties": {
					"last_response": {"anyOf": [{"type": "object", "additionalProperties": true}, {"type": "null"}]}
				}},
				"ObjectDetail": {"type": "object", "properties": {
					"style_settings": {"anyOf": [{"type": "object", "additionalProperties": true}, {"type": "null"}]}
				}},
				"ObjectAnimationDirection": {"type": "object", "properties": {
					"storage_urls": {"type": "object", "additionalProperties": true}
				}},
				"SidescrollerTilesetSummary": {"type": "object", "properties": {
					"tile_size": {"type": "object", "additionalProperties": true}
				}}
			}}
		}`), &doc); err != nil {
			t.Fatal(err)
		}

		return &doc
	}

	doc := load(`{"type": "object", "additionalProperties": true}`)
	if err := typeFreeForms(doc); err != nil {
		t.Fatal(err)
	}

	props := doc.Components.Schemas["GetTilesProResponse"].Properties

	if v := props["storage_urls"].AdditionalProperties.Schema; v == nil || v.Type != openapi.TypeString || v.Format != openapi.FormatURI {
		t.Errorf("storage_urls holds %+v, want URI strings", v)
	}

	rules := nonNull(props["tile_rules"])
	if rules.Properties["tiles"] == nil || rules.Properties["terrains"] == nil || rules.AdditionalProperties != nil {
		t.Errorf("tile_rules is %+v, want its documented properties", rules)
	}

	// each tile holds its bitmask in an object, as recorded: {"tile_2": {"mask": 5}}
	if tile := rules.Properties["tiles"].AdditionalProperties.Schema; tile == nil || tile.Properties["mask"] == nil ||
		tile.Properties["mask"].Type != openapi.TypeInteger {
		t.Errorf("a tile is %+v, want an object of its mask", tile)
	}

	if len(props["tile_rules"].AnyOf) != 2 {
		t.Error("tile_rules may still be null")
	}

	// a job's result holds what an effect's documentation names, and stays open for what other jobs answer
	result := nonNull(doc.Components.Schemas["BackgroundJobResponse"].Properties["last_response"])
	if links := result.Properties["files"]; links == nil || links.AdditionalProperties.Schema.Format != openapi.FormatURI {
		t.Errorf("an effect's files are %+v, want links by file name", links)
	}

	if result.Properties["canvas"] == nil || result.Properties["anchor"] == nil || result.AdditionalProperties == nil ||
		!result.AdditionalProperties.Allowed {
		t.Errorf("a job's result is %+v, want an effect's members and whatever else a job answers", result)
	}

	if style := nonNull(doc.Components.Schemas["ObjectDetail"].Properties["style_settings"]); style.Properties["outline"] == nil {
		t.Errorf("an object's style settings are %+v, want its outline and the rest", style)
	}

	if size := doc.Components.Schemas["SidescrollerTilesetSummary"].Properties["tile_size"].AdditionalProperties.Schema; size == nil ||
		size.Type != openapi.TypeInteger {
		t.Errorf("a tile size holds %+v, want integers", size)
	}

	if err := typeFreeForms(load(`{"type": "object", "additionalProperties": {"type": "string"}}`)); err == nil {
		t.Error("an object typed upstream is no longer free-form, and the entry should fail the run")
	}
}
