package pixellab_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/go-api-libs/api/apitest"
	"github.com/go-api-libs/pixellab/pkg/pixellab"
)

// newClient is a client of a server that answers every request with status and body.
func newClient(t *testing.T, status int, body string) *pixellab.Client {
	t.Helper()

	c, err := pixellab.NewClient(pixellab.WithBearer("token"),
		pixellab.WithBaseURL(apitest.BodyServer(t, status, "application/json", []byte(body))))
	if err != nil {
		t.Fatal(err)
	}

	return c
}

// A validation error reaches the caller whatever it was about: FastAPI repeats the value it turns down, and says what
// it was held to.
func TestValidationError_Input(t *testing.T) {
	t.Parallel()

	for _, input := range []string{`300`, `"wide"`, `true`, `null`, `[1, "a"]`, `{"width": 300, "of": {"a": [1]}}`} {
		c := newClient(t, http.StatusUnprocessableEntity, `{"detail": [{"type": "less_than_equal", "loc": ["body", "image_size", "width"],
			"msg": "Input should be less than or equal to 256", "input": `+input+`, "ctx": {"le": 256, "error": {}}}]}`)

		_, err := c.GetObject(t.Context(), uuid.Nil())
		if err == nil || !strings.HasSuffix(err.Error(), ": Input should be less than or equal to 256") {
			t.Errorf("input %s: %v", input, err)
		}
	}
}

// An object has the settings of its style, and as many rotations as it names: one, or none while it is made.
func TestGetObject(t *testing.T) {
	t.Parallel()

	const urls = `"rotation_urls": {"south": "https://example.com/south.png", "east": null, "north": null, "west": null}`

	for _, tc := range []struct {
		body string
		want []pixellab.Direction
	}{
		{`{"style_settings": {"detail": "medium detail", "shading": "basic shading"}, ` + urls + `}`, []pixellab.Direction{pixellab.DirectionSouth}},
		{`{"style_settings": null, "rotation_urls": null}`, nil},
	} {
		o, err := newClient(t, http.StatusOK, tc.body).GetObject(t.Context(), uuid.Nil())
		if err != nil {
			t.Fatal(err)
		}

		if got := slices.Collect(o.RotationURLs.Keys()); !slices.Equal(got, tc.want) || o.RotationURLs.Length() != len(tc.want) {
			t.Errorf("got %v, %d, want %v", got, o.RotationURLs.Length(), tc.want)
		}

		if _, ok := o.RotationURLs.Get(pixellab.DirectionNorth); ok {
			t.Error("a URL for north, which it does not name")
		}
	}
}
