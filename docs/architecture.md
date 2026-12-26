# Architecture

`go generate` runs `cmd/generate`, which builds the library from PixelLab's own
specification in five steps:

1. **Fetch** (`fetch.go`): replace `api/openapi-v2_original.json`, indented so a
   diff shows what changed upstream, and `api/llms.txt` with their newest. In a
   Claude Code session (`CLAUDECODE`), the copies are used as they are.
2. **Transform** (`transform.go`, `names.go`, `bodies.go`): put the version in
   every path, move the bounds upstream declares beside a reference, as an
   image size's, into a copy of what it refers to, tell in each property of
   an image size what its width and height say beyond their bounds, before
   compress merges the sizes alike but for that, drop the JSON of no
   schema FastAPI declares beside a download's own media type, and the operations
   that are only aliases of another, let a 422's detail be a message as well as
   validation errors, give each 422 upstream declares without a body the
   validation error FastAPI answers it with, let a validation error repeat the
   input it turns down, which may be any `JSONValue`, describe every parameter upstream
   leaves undescribed (`parameters.go`), and name every operation after its
   method and path, and every body after its operation.
   Type every string the API holds to one format (`formats.go`): an ID name
   upstream types anywhere is typed everywhere, and `formats` gives what
   upstream leaves bare, so the library has a `uuid.UUID` or `url.URL`, not a
   `string`. This runs again after the passes, for what the interactions show.
   Give each free-form object `freeForms` (`freeform.go`) names its shape, so
   the library has a map or a struct, not an empty struct that drops every
   key. A job's result is one that stays open: it is given what an operation
   documents of it and no interaction shows yet, an effect's files, canvas,
   timing and anchor, and the interactions add the rest.
   Make an enum of every string `declaredEnums` (`enums.go`) names, or picks
   by a rule, with the values upstream documents, as a template animation, a
   job's status, by what upstream writes of it, or a subscription's status:
   the interactions add the values they show. A recorded 422 that turns a
   value down with those it takes, as an animation template a body template
   does not have, adds them too, and the enum's documentation tells which body
   template takes which: every body template, but one that takes none, as
   `custom`, must have such a 422 recorded.
3. **Passes**: `openapi-enrich` with `api/interactions.json`, then
   `openapi-flatten`, `openapi-compress` and `openapi-flatten` again, as the
   commands of the same names would.
4. **Consolidate** (`consolidate.go`): name the bodies compress merged, and merge
   what upstream repeats per endpoint: the enums of `enumFamilies` and of
   `declaredEnums`, every width-and-height object into `ImageSize`, and every
   object of one URL per direction into `RotationURLs`. An enum joins its
   family only where it shares a value with another, and a plain string of a
   family's property, as a response's `direction`, refers to the merged enum,
   as does what `declaredEnums` names that only an interaction shows, as a
   job's `last_response.status`, whose enum takes every value recorded there.
   A plain string whose recorded example is no value of the enum stays a
   string, as a failed job's `detail`, a message.
   A job's images, which
   upstream gives no schema, are named by their shape: `Image`,
   `DirectionalImages`, `Images` and `JobImages`, either of the two.
5. **Generate**: check the specification with `ValidateStrict`, write
   `api/openapi.json`, the library with `openapi-codegen`, and
   `pkg/pixellab/image_size.go`, a checked constructor per request size:
   its bounds and step, and what `sizeRules` gives of upstream's words, as
   Pixen's maximum area or the sides a tile may have.
   The library's tests replay `api/interactions.json` through the client, so a
   response the API sent that the library cannot read fails them.

Every rule finds what it changes by what upstream cannot rename without
changing the API, a method and path or a schema's shape, never by a name a pass
made up. A table entry that no longer matches anything fails the run, as does a
name two operations or bodies would get.

`pkg/pixellab/errors.go` and `types.go` are written by hand.
