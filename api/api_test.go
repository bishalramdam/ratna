package api_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"ratna/api"
)

// A Go module registered through the api, imported and called from रत्न,
// calling a रत्न function back: the whole embedding round trip.
func TestNativeModuleRoundTrip(t *testing.T) {
	var got []string
	api.RegisterNative("परीक्षण", "राख", func(c api.Caller, line int, args ...api.Object) api.Object {
		for _, a := range args {
			got = append(got, api.Display(a))
		}
		return api.Nil
	})
	api.RegisterNative("परीक्षण", "दुईपटक", func(c api.Caller, line int, args ...api.Object) api.Object {
		if len(args) != 1 || !api.IsCallable(args[0]) {
			return api.NewError(line, "काम चाहिन्छ")
		}
		h := api.NewHash()
		h.Set(&api.String{Value: "क"}, c.Call(line, args[0], []api.Object{&api.Integer{Value: 21}}))
		return h
	})

	code := api.Run(`प = "परीक्षण" ल्याउ
प.राख(४२, "नमस्ते")
न = प.दुईपटक(काम(x) x * २ सकियो)
प.राख(न.क)`, "")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if want := "४२ नमस्ते ४२"; strings.Join(got, " ") != want {
		t.Fatalf("got %q, want %q", strings.Join(got, " "), want)
	}
}

func TestRunReportsErrors(t *testing.T) {
	r, w, _ := os.Pipe()
	stderr := os.Stderr
	os.Stderr = w
	code := api.Run("१ / ०", "")
	w.Close()
	os.Stderr = stderr
	var out bytes.Buffer
	io.Copy(&out, r)
	if code != 1 || !strings.Contains(out.String(), "लाइन १") {
		t.Fatalf("exit %d, stderr %q", code, out.String())
	}
}
