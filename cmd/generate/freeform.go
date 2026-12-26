package main

import (
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"slices"

	"github.com/MarkRosemaker/openapi"
)

// freeForms gives the objects upstream declares free-form (additionalProperties: true) the shape the API holds them
// to, by "Schema.property" of the original, so that the library has a map or a struct where it would otherwise have
// an empty struct that drops every key. An entry needs evidence of the shape, which its comment gives. An entry that
// matches nothing, or no free-form object, fails the run.
var freeForms = map[string]func() *openapi.Schema{
	// "Download URLs for each tile (e.g. {"tile_0": "https://...", "tile_1": "https://..."})"
	"GetTilesProResponse.storage_urls": func() *openapi.Schema {
		return mapOf(&openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURI})
	},
	// "rule_type edge|corner|outline, arity 4 (square/iso edges or corners) or 6 (hex edges), connectivity
	// same|other, terrains [feature, background], and tiles keyed like storage_urls with each tile's bitmask", which a
	// recorded tile set holds in an object of its own, as {"tile_2": {"mask": 5}}
	"GetTilesProResponse.tile_rules": func() *openapi.Schema {
		s := &openapi.Schema{Type: openapi.TypeObject}
		s.Properties.Set("rule_type", &openapi.Schema{
			Type: openapi.TypeString, Enum: jsonStrings("edge", "corner", "outline"),
			Description: "How tiles connect: by their edges, their corners or an outline.",
		})
		s.Properties.Set("arity", &openapi.Schema{
			Type: openapi.TypeInteger, Description: "How many edges or corners a tile connects by: 4, or 6 for hex edges.",
		})
		s.Properties.Set("connectivity", &openapi.Schema{
			Type: openapi.TypeString, Enum: jsonStrings("same", "other"),
			Description: "What a set bit connects to: the same terrain, or the other.",
		})
		s.Properties.Set("terrains", &openapi.Schema{
			Type: openapi.TypeArray, Items: &openapi.Schema{Type: openapi.TypeString},
			Description: "The feature terrain, then the background.",
		})
		tile := &openapi.Schema{Type: openapi.TypeObject, Required: []string{"mask"}}
		tile.Properties.Set("mask", &openapi.Schema{
			Type: openapi.TypeInteger,
			Description: "The tile's bitmask. Edge/4: bit0=N bit1=E bit2=S bit3=W; edge/6: hex edges CCW from vertex 0; " +
				"corner/4: NW<<3|NE<<2|SW<<1|SE.",
		})

		tiles := mapOf(tile)
		tiles.Description = "Each tile's placement, keyed like storage_urls. A tile absent is stamp-only."
		s.Properties.Set("tiles", tiles)

		return s
	},
	// {"detail": "medium detail", "outline": "single color black outline", "shading": "basic shading"} of upstream's
	// example, and the generation_mode a character's, which are the same, are recorded with besides
	"ObjectDetail.style_settings": func() *openapi.Schema {
		s := &openapi.Schema{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Allowed: true}}
		for _, prop := range []string{"detail", "outline", "shading", "generation_mode"} {
			s.Properties.Set(prop, &openapi.Schema{Type: openapi.TypeString})
		}

		return s
	},
	// "Frame URLs for this direction, e.g. {"frames": ["...", ...]}"
	"ObjectAnimationDirection.storage_urls": func() *openapi.Schema {
		s := &openapi.Schema{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Allowed: true}}
		s.Properties.Set("frames", &openapi.Schema{
			Type: openapi.TypeArray, Items: &openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURI},
		})

		return s
	},
	// a width and a height, as upstream declares the tile_size of a TilesetSummary, which is listed the same way
	"SidescrollerTilesetSummary.tile_size": func() *openapi.Schema {
		return mapOf(&openapi.Schema{Type: openapi.TypeInteger})
	},
	// What POST /vfx documents of its job's result: "`files`: download links (no auth needed): `<name>.gif`, the
	// spritesheet `<name>.png` + `<name>.json`", "`effect_id`, `name`, `edit_url`, `message` (what the artist made)",
	// "`canvas` {w, h}, `frames`, `fps`, `loop`, `anchor` {kind, x, y}, `parts`" and "`conversation`". The links are
	// read as an object keyed by file name, which the words allow and no recorded effect has shown yet; `parts` is
	// left out, its shape being nowhere said. A job's result stays open besides: the interactions add what the other
	// endpoints' jobs answer.
	"BackgroundJobResponse.last_response": func() *openapi.Schema {
		s := &openapi.Schema{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Allowed: true}}

		files := mapOf(&openapi.Schema{Type: openapi.TypeString, Format: openapi.FormatURI})
		files.Description = "An effect's download links, by file name: its GIF, its spritesheet PNG and that sheet's JSON."
		s.Properties.Set("files", files)

		for _, text := range [][2]string{
			{"effect_id", "The effect's id in My effects."},
			{"name", "The effect's name in My effects and in its file names."},
			{"edit_url", "Opens the effect in the website's VFX creator."},
			{"message", "What the effects artist made."},
			{"conversation", "Passed back with effect_id, a change to the effect is priced as a change."},
		} {
			s.Properties.Set(text[0], &openapi.Schema{Type: openapi.TypeString, Description: text[1]})
		}

		canvas := &openapi.Schema{Type: openapi.TypeObject, Required: []string{"w", "h"}, Description: "An effect's canvas."}
		canvas.Properties.Set("w", &openapi.Schema{Type: openapi.TypeInteger, Description: "Width in pixels"})
		canvas.Properties.Set("h", &openapi.Schema{Type: openapi.TypeInteger, Description: "Height in pixels"})
		s.Properties.Set("canvas", canvas)

		s.Properties.Set("frames", &openapi.Schema{Type: openapi.TypeInteger, Description: "How many frames an effect has."})
		s.Properties.Set("fps", &openapi.Schema{Type: openapi.TypeInteger, Description: "An effect's frames per second."})
		s.Properties.Set("loop", &openapi.Schema{Type: openapi.TypeBoolean, Description: "An effect loops (else plays once)."})

		anchor := &openapi.Schema{Type: openapi.TypeObject, Description: "Where an effect's anchor is on its canvas."}
		anchor.Properties.Set("kind", &openapi.Schema{Type: openapi.TypeString, Description: "What the anchor is."})
		anchor.Properties.Set("x", &openapi.Schema{Type: openapi.TypeNumber, Description: "From the canvas's left, in pixels"})
		anchor.Properties.Set("y", &openapi.Schema{Type: openapi.TypeNumber, Description: "From the canvas's top, in pixels"})
		s.Properties.Set("anchor", anchor)

		return s
	},
}

// jsonStrings is the strings as JSON, as an enum holds them.
func jsonStrings(ss ...string) []jsontext.Value {
	vs := make([]jsontext.Value, len(ss))
	for i, s := range ss {
		vs[i] = jsontext.Value(`"` + s + `"`)
	}

	return vs
}

// mapOf is an object of any keys, each holding a value of a schema.
func mapOf(values *openapi.Schema) *openapi.Schema {
	return &openapi.Schema{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Schema: values}}
}

// typeFreeForms gives each object freeForms names its shape, keeping what upstream says of it besides: its title,
// its description, and that it may be null.
func typeFreeForms(doc *openapi.Document) error {
	unused := maps.Clone(freeForms)

	for name, s := range doc.Components.Schemas.ByIndex() {
		for prop, p := range s.Properties.ByIndex() {
			key := name + "." + prop

			shape, ok := freeForms[key]
			if !ok {
				continue
			}

			delete(unused, key)

			o := nonNull(p)
			if o.Type != openapi.TypeObject || len(o.Properties) > 0 || o.AdditionalProperties == nil ||
				o.AdditionalProperties.Schema != nil || !o.AdditionalProperties.Allowed {
				return fmt.Errorf("%s: not a free-form object any more", key)
			}

			typed := shape()
			o.Properties, o.AdditionalProperties = typed.Properties, typed.AdditionalProperties
		}
	}

	if len(unused) > 0 {
		return fmt.Errorf("freeForms names what is not there any more: %v", slices.Sorted(maps.Keys(unused)))
	}

	return nil
}
