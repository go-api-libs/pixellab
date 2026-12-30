# When upstream outgrows cmd/generate

`cmd/generate` names, types and merges what PixelLab's specification holds by
rules, with ten tables for what no rule can know. When upstream changes in a
way a rule no longer fits, `go generate` fails and names the one to update:

- `operationNames` in `names.go`: an operation's name, by method and path.
- `typeNames` in `names.go`: a schema whose own name says too little of it.
- `sizeRules` in `imagesize.go`: what upstream says of a request's image size
  in words alone, as a maximum area.
- `bodyNames` in `bodies.go`: a body several operations share.
- `enumFamilies` in `consolidate.go`: the properties whose enums are merged.
- `declaredEnums` in `enums.go`: a string upstream holds to values it does not
  declare, with the values it documents, by where it is or by a rule, as
  `isJobStatus`.
- `freeForms` in `freeform.go`: the shape of an object upstream leaves
  free-form, a map or a struct. An entry needs evidence of it, which its
  comment gives.
- `parameterDescriptions` and `operationParameterDescriptions` in
  `parameters.go`: what a parameter upstream leaves undescribed is, by its
  name, or by method, path and name where the name says too little. The
  generated specification must pass `ValidateStrict`, which wants every
  parameter described.
- `formats` in `formats.go`: the format of a string upstream leaves bare. An
  entry needs evidence that the API holds it to that format, which its comment
  gives.

In Claude Code and CI, `go generate` uses the committed copies of the
specification and `api/llms.txt`, so `make verify` compares against them.
Where PixelLab refuses the fetch with 403 Forbidden, as a host may refuse the
server devtool's scheduled runs use, it keeps the committed copy and logs that
it did; any other answer but 200 fails.
