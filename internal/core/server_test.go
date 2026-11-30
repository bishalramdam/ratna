package core

import (
	"net/http/httptest"
	"net/url"
	"ratna/internal/object"
	"strings"
	"testing"
)

// goCaller calls builtins directly, so the handler can be tested without
// an engine. internal/engine/server_test.go tests it with real रत्न code.
type goCaller struct{}

func (goCaller) Call(line int, fn object.Object, args []object.Object) object.Object {
	return fn.(*object.Builtin).Fn(goCaller{}, line, args...)
}

func (goCaller) Import(line int, spec string) object.Object { return NoImporter(line) }

func handlerFor(f func(req *object.Hash) object.Object) *object.Builtin {
	return &object.Builtin{Name: "test", Fn: func(c object.Caller, line int, args ...object.Object) object.Object {
		return f(args[0].(*object.Hash))
	}}
}

func field(h *object.Hash, key string) object.Object {
	v, _ := h.Get(&object.String{Value: key})
	return v
}

func str(s string) *object.String { return &object.String{Value: s} }

func TestHandlerRequestAndText(t *testing.T) {
	var seen *object.Hash
	h := httpHandler(goCaller{}, 1, handlerFor(func(req *object.Hash) object.Object {
		seen = req
		return str("<h1>नमस्ते</h1>")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/%E0%A4%A8%E0%A4%AE?नाम="+url.QueryEscape("राम"), nil))

	if rec.Code != 200 || rec.Body.String() != "<h1>नमस्ते</h1>" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("content type %q", ct)
	}
	if got := object.Display(field(seen, "विधि")); got != "GET" {
		t.Errorf("विधि = %q", got)
	}
	if got := object.Display(field(seen, "बाटो")); got != "/नम" {
		t.Errorf("बाटो = %q", got)
	}
	if got := object.Display(field(field(seen, "प्रश्न").(*object.Hash), "नाम")); got != "राम" {
		t.Errorf("प्रश्न.नाम = %q", got)
	}
}

func TestHandlerPostForm(t *testing.T) {
	var seen *object.Hash
	h := httpHandler(goCaller{}, 1, handlerFor(func(req *object.Hash) object.Object {
		seen = req
		return str("ok")
	}))
	r := httptest.NewRequest("POST", "/", strings.NewReader("नाम=सीता"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if got := object.Display(field(seen, "शरीर")); got != "नाम=सीता" {
		t.Errorf("शरीर = %q", got)
	}
	if got := object.Display(field(field(seen, "प्रश्न").(*object.Hash), "नाम")); got != "सीता" {
		t.Errorf("प्रश्न.नाम = %q", got)
	}
}

func TestHandlerDictionaryAndError(t *testing.T) {
	h := httpHandler(goCaller{}, 1, handlerFor(func(req *object.Hash) object.Object {
		if object.Display(field(req, "बाटो")) == "/गल्ती" {
			return NewError(3, "केही बिग्रियो")
		}
		res := object.NewHash()
		res.Set(str("स्थिति"), &object.Integer{Value: 404})
		res.Set(str("शरीर"), str("छैन"))
		res.Set(str("किसिम"), str("text/plain"))
		return res
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 404 || rec.Body.String() != "छैन" || rec.Header().Get("Content-Type") != "text/plain" {
		t.Errorf("got %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("Content-Type"))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/गल्ती", nil))
	if rec.Code != 500 || rec.Body.String() != "लाइन ३: केही बिग्रियो" {
		t.Errorf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestSafe(t *testing.T) {
	got := Builtins["सुरक्षित"].Fn(goCaller{}, 1, str(`<script>alert("x")</script>`))
	want := "&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;"
	if object.Display(got) != want {
		t.Errorf("got %q, want %q", object.Display(got), want)
	}
}
