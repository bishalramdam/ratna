package core

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"ratna/internal/object"
	"strconv"
	"sync"
)

// Serve starts the web server for सर्भर. Tests replace it so they can send
// requests to the handler without opening a port.
var Serve = func(addr string, h http.Handler) error { return http.ListenAndServe(addr, h) }

// addServerBuiltins adds सर्भर and सुरक्षित. builtins.go calls it last, so
// they come at the end of BuiltinList.
func addServerBuiltins(add func(name string, fn object.BuiltinFunction)) {
	// सर्भर — start a web server: सर्भर(८०८०, काम(अनुरोध) … सकियो).
	// It runs until the program is stopped (Ctrl+C).
	add("सर्भर", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "सर्भर", args, 2); err != nil {
			return err
		}
		port, ok := args[0].(*object.Integer)
		if !ok {
			return NewError(line, "सर्भर को पहिलो मान पोर्ट (संख्या) हुनुपर्छ, %s होइन", args[0].Type())
		}
		switch args[1].(type) {
		case *object.Function, *object.Closure, *object.Builtin:
		default:
			return NewError(line, "सर्भर को दोस्रो मान काम हुनुपर्छ, %s होइन", args[1].Type())
		}
		p := strconv.FormatInt(port.Value, 10)
		fmt.Fprintf(Out, "सर्भर चल्यो: http://localhost:%s  (रोक्न Ctrl+C)\n", p)
		if err := Serve(":"+p, httpHandler(c, line, args[1])); err != nil {
			return NewError(line, "पोर्ट %s खोल्न सकिएन: %s", Num(port.Value), err)
		}
		return NIL
	})

	// सुरक्षित — make text safe to put inside HTML: < > & ' " become entities.
	add("सुरक्षित", func(c object.Caller, line int, args ...object.Object) object.Object {
		if err := want(line, "सुरक्षित", args, 1); err != nil {
			return err
		}
		return &object.String{Value: html.EscapeString(object.Display(args[0]))}
	})
}

// httpHandler turns a रत्न function into an http.Handler. For each request
// it calls fn with one शब्दकोश:
//
//	विधि   method, e.g. "GET"
//	बाटो   path, e.g. "/नमस्ते" (already decoded)
//	प्रश्न   query and form values: name → first value
//	शरीर   the request body as text
//
// fn returns either text (the HTML page, status 200), or a शब्दकोश with
// स्थिति (status), शरीर (body) and किसिम (content type).
func httpHandler(c object.Caller, line int, fn object.Object) http.Handler {
	var mu sync.Mutex // the engines are not safe to use from two goroutines at once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		_ = r.ParseForm()

		query := object.NewHash()
		for name, values := range r.Form {
			if len(values) > 0 {
				query.Set(&object.String{Value: name}, &object.String{Value: values[0]})
			}
		}
		req := object.NewHash()
		req.Set(&object.String{Value: "विधि"}, &object.String{Value: r.Method})
		req.Set(&object.String{Value: "बाटो"}, &object.String{Value: r.URL.Path})
		req.Set(&object.String{Value: "प्रश्न"}, query)
		req.Set(&object.String{Value: "शरीर"}, &object.String{Value: string(body)})

		mu.Lock()
		result := c.Call(line, fn, []object.Object{req})
		mu.Unlock()

		status, kind, text := http.StatusOK, "text/html; charset=utf-8", ""
		switch v := result.(type) {
		case *object.Error:
			fmt.Fprintln(os.Stderr, "✗ "+v.Message)
			status, kind, text = http.StatusInternalServerError, "text/plain; charset=utf-8", v.Message
		case *object.String:
			text = v.Value
		case *object.Hash:
			if s, ok := v.Get(&object.String{Value: "स्थिति"}); ok {
				if n, ok := s.(*object.Integer); ok && n.Value >= 100 && n.Value <= 999 {
					status = int(n.Value)
				}
			}
			if b, ok := v.Get(&object.String{Value: "शरीर"}); ok {
				text = object.Display(b)
			}
			if k, ok := v.Get(&object.String{Value: "किसिम"}); ok {
				kind = object.Display(k)
			}
		case nil:
		default:
			text = object.Display(result)
		}
		w.Header().Set("Content-Type", kind)
		w.WriteHeader(status)
		io.WriteString(w, text)
	})
}
