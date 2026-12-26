package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/MarkRosemaker/openapi"
	edit "github.com/MarkRosemaker/openapi-edit"
)

// The recorded interactions call the API at its host, with the version in the path.
const (
	serverURL  = "https://api.pixellab.ai"
	pathPrefix = "/v2"
)

// transform makes the original fit for generating a library: every path carries the version the original leaves to
// its server.
func transform(doc *openapi.Document) error {
	doc.Info.Description = strings.TrimSpace(doc.Info.Description)
	doc.Servers = openapi.Servers{{URL: serverURL}}

	paths := make(openapi.Paths, len(doc.Paths))
	for path, item := range doc.Paths.ByIndex() {
		paths.Set(pathPrefix+path, item)
	}

	doc.Paths = paths

	if err := narrowRefs(doc); err != nil {
		return err
	}

	describeSizes(doc)

	dropEmptyJSON(doc)

	if err := detailEitherWay(doc); err != nil {
		return err
	}

	if err := openValidationErrors(doc); err != nil {
		return err
	}

	return validationBodies(doc)
}

// validationBodies gives each 422 upstream declares without a body the one FastAPI answers every 422 with, as it
// declares for most: a 422 recorded of one, as an animation template a body template does not have, is then the
// validation error it is, not a type of its own.
func validationBodies(doc *openapi.Document) error {
	if doc.Components.Schemas["HTTPValidationError"] == nil {
		return errors.New("no HTTPValidationError any more")
	}

	for _, item := range doc.Paths.ByIndex() {
		for _, op := range item.Operations {
			r := op.Responses["422"]
			if r == nil || r.Ref != nil || r.Value == nil || len(r.Value.Content) > 0 {
				continue
			}

			r.Value.Content = openapi.Content{
				"application/json": {Schema: edit.SchemaRef(doc, "HTTPValidationError")},
			}
		}
	}

	return nil
}

// narrowRefs moves the properties upstream declares beside a reference, which may be null, into a copy of what it
// refers to, as an image size's bounds beside {"$ref": ".../ProFlashImageSize"} or beside {"anyOf": [{"$ref": ...},
// {"type": "null"}]}: they narrow what the reference allows, which a reference cannot say itself.
func narrowRefs(doc *openapi.Document) error {
	for name, s := range doc.Components.Schemas.ByIndex() {
		for prop, p := range s.Properties.ByIndex() {
			if len(p.Properties) == 0 {
				continue
			}

			ref := nonNull(p)
			if ref.Ref == nil {
				return fmt.Errorf("%s.%s: properties beside something other than a reference", name, prop)
			}

			narrowed := *ref.Ref.Value
			narrowed.Title, narrowed.Description = "", ""
			narrowed.Properties = maps.Clone(narrowed.Properties)

			for key, bounds := range p.Properties.ByIndex() {
				if narrowed.Properties[key] == nil {
					return fmt.Errorf("%s.%s: %s has no property %q", name, prop, ref.Ref.Identifier, key)
				}

				narrowed.Properties.Set(key, bounds)
			}

			if ref == p {
				narrowed.Description = p.Description
			} else {
				p.Properties, p.Required = nil, nil
			}

			ref.Replace(&narrowed)
		}
	}

	return nil
}

// detailEitherWay lets the detail of a 422 be a message as well as the validation errors upstream declares: the API
// answers a generation it turns down with {"detail": "Generation failed"}.
func detailEitherWay(doc *openapi.Document) error {
	s, ok := doc.Components.Schemas["HTTPValidationError"]
	if !ok || s.Properties["detail"] == nil || s.Properties["detail"].Type != openapi.TypeArray {
		return errors.New("HTTPValidationError has no array of details any more")
	}

	errs := *s.Properties["detail"]
	errs.Title = ""
	s.Properties["detail"].Replace(&openapi.Schema{
		Title: "Detail",
		OneOf: openapi.SchemaList{{Type: openapi.TypeString}, &errs},
	})

	return nil
}

// openValidationErrors lets a validation error hold what FastAPI puts into it: the input it turns down, which may be
// anything a caller sent, and the context, as {"le": 256}, of values as free. Codegen makes an empty struct of what a
// schema leaves open, which reads neither, and so not the error.
func openValidationErrors(doc *openapi.Document) error {
	s := doc.Components.Schemas["ValidationError"]
	if s == nil || !isUntyped(s.Properties["input"]) || !isUntyped(s.Properties["ctx"]) {
		return errors.New("ValidationError has no input and ctx of any value any more")
	}

	value := func() *openapi.Schema { return edit.SchemaRef(doc, "JSONValue") }

	doc.Components.Schemas.Set("JSONValue", &openapi.Schema{Title: "JSONValue", Description: "Any JSON value."})
	doc.Components.Schemas["JSONValue"].AnyOf = openapi.SchemaList{
		{Type: openapi.TypeString},
		{Type: openapi.TypeNumber},
		{Type: openapi.TypeBoolean},
		{Type: openapi.TypeObject, AdditionalProperties: &openapi.AdditionalProperties{Schema: value()}},
		{Type: openapi.TypeArray, Items: value()},
	}

	s.Properties.Set("input", value())
	s.Properties["ctx"].AdditionalProperties = &openapi.AdditionalProperties{Schema: value()}

	return nil
}

// isUntyped reports whether s says nothing of its value, or no more than that it is an object.
func isUntyped(s *openapi.Schema) bool {
	return s != nil && s.Ref == nil && (s.Type == "" || s.Type == openapi.TypeObject) && len(s.Properties) == 0 &&
		s.AdditionalProperties == nil && len(s.AnyOf) == 0
}

// dropEmptyJSON removes the JSON of no schema FastAPI declares beside a response's own media type, as a ZIP download's,
// which would leave the client unable to read the download.
func dropEmptyJSON(doc *openapi.Document) {
	for _, item := range doc.Paths.ByIndex() {
		for _, op := range item.Operations {
			for _, rsp := range op.Responses.ByIndex() {
				if rsp.Value == nil || len(rsp.Value.Content) < 2 {
					continue
				}

				if mt, ok := rsp.Value.Content["application/json"]; ok && isEmptySchema(mt.Schema) {
					delete(rsp.Value.Content, "application/json")
				}
			}
		}
	}
}

// isEmptySchema reports whether s says nothing of a value: a schema of no keywords.
func isEmptySchema(s *openapi.Schema) bool {
	if s == nil {
		return true
	}

	b, err := json.Marshal(s)

	return err == nil && string(b) == "{}"
}
