package sanitizer

import (
	"strings"
	"testing"
)

func TestLazyImageAttributes(t *testing.T) {
	in := `<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw=" data-src="/img/a.png" data-lazy-src="b.jpg" data-original="//cdn.example.org/c.png" width="640" height="360">`
	out := Sanitize("https://example.com/post/", in)
	wants := []string{
		`src="data:image/gif;base64,R0lGODlhAQABAAAAACw="`,
		`data-src="https://example.com/img/a.png"`,
		`data-lazy-src="https://example.com/post/b.jpg"`,
		`data-original="https://cdn.example.org/c.png"`,
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestLazyImageWithoutSrc(t *testing.T) {
	in := `<img data-src="/img/a.png" width="640" height="360">`
	out := Sanitize("https://example.com/post/", in)
	if out != `<img data-src="https://example.com/img/a.png" width="640" height="360" loading="lazy" referrerpolicy="no-referrer"/>` {
		t.Fatalf("unexpected output %q", out)
	}
}
