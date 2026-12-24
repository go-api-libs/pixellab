package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/MarkRosemaker/openapi"
)

// parameterDescriptions describes, by name, the parameters upstream leaves undescribed: each names the same thing
// wherever it is. An entry no parameter uses fails the run.
var parameterDescriptions = map[string]string{
	"background_id":      "The ID of the parallax background.",
	"character_id":       "The ID of the character.",
	"object_id":          "The ID of the object.",
	"animation_group_id": "The `animation_group_id` of the animation.",
	"direction":          "The direction to delete.",
	"mood":               "The expression to delete.",
	"effect_id":          "The ID of the saved effect.",
	"song_id":            "The ID of the song.",
	"sound_effect_id":    "The ID of the sound effect.",
	"tileset_id":         "The ID of the tileset.",
	"tile_id":            "The ID of the tile.",
	"room_id":            "The ID of the room.",
	"item_id":            "The equipment item's `item_id`, from `GET /characters/{character_id}/equipment`.",
	"ui_asset_id":        "The ID of the UI asset.",
	"job_id":             "The ID of the job.",
	"ticket":             "The ticket of the upload URL that the MCP tool `get_upload_url` returns.",
	"limit":              "Maximum number of results to return",
	"offset":             "Number of results to skip",
}

// operationParameterDescriptions describes, by method and path and then by name, the parameters upstream leaves
// undescribed whose name alone says too little. An entry that names no undescribed parameter fails the run.
var operationParameterDescriptions = map[string]map[string]string{
	"GET /map-objects/{object_id}": {"object_id": "The ID of the map object."},
	"DELETE /objects/{object_id}/animations": { // as upstream describes the same parameters of a character's
		"animation_type":     "Animation type to delete, matched against an animation's display name or animation name.",
		"animation_group_id": "The `animation_group_id` of the animation to delete; pass it when a name matches several.",
		"direction":          "Single direction to delete (e.g. 'south'). Omit for all.",
	},
	"GET /pro-flash/cost": {
		"operation":    "The Pro Flash operation to estimate the cost of.",
		"width":        "The width of the image, in pixels.",
		"height":       "The height of the image, in pixels.",
		"n_directions": "The number of directions of the character or object.",
	},
}

// describeParameters gives each parameter upstream leaves undescribed the description operationParameterDescriptions
// or else parameterDescriptions gives it.
func describeParameters(doc *openapi.Document) error {
	unusedNames := maps.Clone(parameterDescriptions)
	unused := map[string]bool{}

	for op, names := range operationParameterDescriptions {
		for name := range names {
			unused[op+" "+name] = true
		}
	}

	for path, item := range doc.Paths.ByIndex() {
		for method, op := range item.Operations {
			for _, p := range slices.Concat(item.Parameters, op.Parameters) {
				if p.Value == nil || p.Value.Description != "" {
					continue
				}

				key := method + " " + string(path)
				if d, ok := operationParameterDescriptions[key][p.Value.Name]; ok {
					delete(unused, key+" "+p.Value.Name)

					p.Value.Description = d

					continue
				}

				if d, ok := parameterDescriptions[p.Value.Name]; ok {
					delete(unusedNames, p.Value.Name)

					p.Value.Description = d
				}
			}
		}
	}

	for name := range unusedNames {
		unused[name] = true
	}

	if len(unused) > 0 {
		return fmt.Errorf("parameter descriptions name what the specification no longer leaves undescribed: %s",
			strings.Join(slices.Sorted(maps.Keys(unused)), ", "))
	}

	return nil
}
