package watch

import (
	"invido-site/src/idl"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestTraversePostAbstract(t *testing.T) {
	long := strings.Repeat("perché ", 30)
	tests := []struct{ name, body, want string }{
		{"first paragraph", "<p>Ciao a\ntutti</p><p>Altro testo</p>", "Ciao a tutti"},
		{"skip link and image", `<p><a href="x">link</a></p><p><img src="y"/></p><div>no</div><p>Testo valido</p>`, "Testo valido"},
		{"skip short text", "<p>Il</p><p>Testo valido</p>", "Testo valido"},
		{"no text", `<p><a href="x">link</a></p>`, ""},
		{"long text", "<p>" + long + "</p>", strings.TrimSpace(strings.Repeat("perché ", 15)) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := html.Parse(strings.NewReader("<header><h1>T</h1></header><section>" + tt.body + "</section>"))
			if err != nil {
				t.Fatal(err)
			}
			item := idl.PostItem{}
			traversePost(doc, &item)
			if item.Abstract != tt.want {
				t.Errorf("expected %q, but got %q", tt.want, item.Abstract)
			}
		})
	}
}
