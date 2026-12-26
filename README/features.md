- **Typed throughout**: what PixelLab documents in words, such as the values of an outline or a job's status, is an enum
  here, an ID is a `uuid.UUID` and a link a `url.URL`.
- **Image sizes that fit**: a constructor per request, such as `NewImageSizeForCreateImagePixflux`, checks a size before
  it costs a generation.
- **Rotations**: `RotationURLs` goes through the directions there are, in the order of PixelLab's own exports.
- **Errors**: a `*pixellab.HTTPValidationError` says what the API turned down.
- **Debug mode**: with `pixellab.WithDebugFile`, a response the client cannot decode is decoded as far as possible and
  added to that file, masked, for the specification to learn from.
