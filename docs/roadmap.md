# Roadmap

Work not yet done in this module.

- **Record an effect.** The files, canvas, timing and anchor in the result of
  `CreateVfx`'s job are typed by the words of its documentation, since no
  recording has one, and its `parts` are left out: their shape is nowhere
  said. See `freeForms` in `cmd/generate/freeform.go`.
- **The parameters of a tileset.** `generation_parameters` of a tileset's
  metadata is the one free-form object without a shape: upstream says nothing
  of what it holds, and no recording shows it. Until then, a tileset that has
  any fails to decode outside debug mode.
