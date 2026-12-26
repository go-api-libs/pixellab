To install the library, use the following command:

```shell
go get github.com/go-api-libs/pixellab/pkg/pixellab
```

The client reads your API token from `PIXEL_LAB_API_TOKEN`, or takes it with `pixellab.WithBearer`.

### Example: Generate an Image

```go
package main

import (
	"context"
	"encoding/base64"
	"os"

	"github.com/go-api-libs/pixellab/pkg/pixellab"
)

func main() {
	c, err := pixellab.NewClient()
	if err != nil {
		panic(err)
	}

	size, err := pixellab.NewImageSizeForCreateImagePixflux(64, 64)
	if err != nil {
		panic(err)
	}

	rsp, err := c.CreateImagePixflux(context.Background(), pixellab.CreateImagePixfluxRequest{
		Description:  "a wizard's tower at dusk",
		ImageSize:    size,
		NoBackground: true,
	})
	if err != nil {
		panic(err)
	}

	png, err := base64.StdEncoding.DecodeString(rsp.Image.Base64)
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile("tower.png", png, 0o644); err != nil {
		panic(err)
	}
}
```

Most other calls start a job and return its ID: ask for it with `GetBackgroundJob` until its status is
`JobStatusCompleted` or `JobStatusFailed`.
