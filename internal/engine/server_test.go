package engine

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"ratna/internal/core"
	"strings"
	"testing"
)

// A रत्न web app. सर्भर would block forever, so the test swaps core.Serve
// for a function that sends a few requests to the handler and returns.
const webApp = `गन = {भेट: ०}
सर्भर(८०८०, काम(अ)
  गन.भेट += १
  अ.बाटो == "/गल्ती" भने
    छैन()
  सकियो
  अ.बाटो == "/कोश" भने
    {स्थिति: ४०४, शरीर: "छैन", किसिम: "text/plain"} फर्काउ
  सकियो
  "#{अ.विधि} #{अ.बाटो} #{सुरक्षित(अ.प्रश्न["नाम"] वा "साथी")} #{गन.भेट}"
सकियो)
"बन्द भयो, भेट: #{गन.भेट}" भन
`

func TestServer(t *testing.T) {
	defer func(old func(string, http.Handler) error) { core.Serve = old }(core.Serve)

	for _, name := range []string{"vm", "eval"} {
		var log strings.Builder
		core.Serve = func(addr string, h http.Handler) error {
			fmt.Fprintf(&log, "addr %s\n", addr)
			for _, path := range []string{
				"/%E0%A4%A8%E0%A4%AE%E0%A4%B8%E0%A5%8D%E0%A4%A4%E0%A5%87?%E0%A4%A8%E0%A4%BE%E0%A4%AE=%3Cscript%3E",
				"/गल्ती", // a runtime error: 500, and the server keeps going
				"/कोश",
				"/",
			} {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
				fmt.Fprintf(&log, "%d %s | %s\n", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
			}
			return nil
		}
		out := run(t, name, webApp)
		got := log.String()

		want := `addr :8080
200 text/html; charset=utf-8 | GET /नमस्ते &lt;script&gt; १
500 text/plain; charset=utf-8 | लाइन ५: 'छैन' नाम भेटिएन
404 text/plain | छैन
200 text/html; charset=utf-8 | GET / साथी ४
`
		if got != want {
			t.Errorf("%s: requests\n%s\nwant\n%s", name, got, want)
		}
		if !strings.Contains(out, "सर्भर चल्यो: http://localhost:8080") || !strings.Contains(out, "बन्द भयो, भेट: ४") {
			t.Errorf("%s: output\n%s", name, out)
		}
	}
}

func TestServerErrors(t *testing.T) {
	defer func(old func(string, http.Handler) error) { core.Serve = old }(core.Serve)
	core.Serve = func(string, http.Handler) error { return fmt.Errorf("address already in use") }

	for src, want := range map[string]string{
		`सर्भर("८०", काम(अ) "" सकियो)`: "✗ लाइन १: सर्भर को पहिलो मान पोर्ट (संख्या) हुनुपर्छ",
		`सर्भर(८०, ५)`:                 "✗ लाइन १: सर्भर को दोस्रो मान काम हुनुपर्छ",
		`सर्भर(८०८०)`:                  "✗ लाइन १: सर्भर लाई २ वटा मान चाहिन्छ",
		`सर्भर(८०८०, काम(अ) "" सकियो)`: "✗ लाइन १: पोर्ट ८०८० खोल्न सकिएन: address already in use",
		`सुरक्षित("<b>'क' & ख</b>")`:   "&lt;b&gt;&#39;क&#39; &amp; ख&lt;/b&gt;",
	} {
		for _, name := range []string{"vm", "eval"} {
			if out := run(t, name, src); !strings.Contains(out, want) {
				t.Errorf("%s %s:\n got %q\nwant %q", name, src, out, want)
			}
		}
	}
}
