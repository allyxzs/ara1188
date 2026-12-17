package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{
		"/api/health": `"porta":11880`, "/api/demo": `"level":"tender"`, "/": "ara1188-lang",
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s -> %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
func keysOf(lang string) map[string]bool {
	start := strings.Index(pageHTML, `"`+lang+`":`)
	rest := pageHTML[start:]
	end := strings.Index(rest[1:], "\n \"")
	block := rest
	if end >= 0 {
		block = rest[:end+1]
	}
	re := regexp.MustCompile(`(?m)^\s*"([a-z_]+)":`)
	out := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		if m[1] != lang {
			out[m[1]] = true
		}
	}
	return out
}
func TestTrilingual(t *testing.T) {
	if !strings.Contains(pageHTML, "localStorage") {
		t.Fatal("localStorage missing")
	}
	en, pt, es := keysOf("en"), keysOf("pt"), keysOf("es")
	if len(en) == 0 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), other) {
				t.Fatalf("%s lacks link %s", f, other)
			}
		}
	}
	_ = http.MethodGet
}
