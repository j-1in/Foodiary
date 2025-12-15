package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-playground/form/v4"
	"github.com/justinas/nosurf"
)

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		// debug.Stack() returns a byte slice that is converted to a string for the stack trace
		trace = string(debug.Stack())
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri, "trace", trace)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// send specific status code and
func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

func (app *application) render(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	page string,
	data templateData,
) {
	// Retrieve the appropriate template set from the cache
	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exists", page)
		app.serverError(w, r, err)
		return
	}

	// initialise a new buffer
	buf := new(bytes.Buffer)

	// Execute the template set and write the response body to the buffer
	// - instead of writing directly to the http.ResponseWriter so errors can be handled first
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Write out the provided HTTP status code
	w.WriteHeader(status)

	// err := ts.ExecuteTemplate(w, "base", data)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// }
	buf.WriteTo(w)
}

func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		CurrentYear:     time.Now().Year(),
		Flash:           app.sessionManager.PopString(r.Context(), "flash"),
		IsAuthenticated: app.isAuthenticated(r),
		CSRFToken:       nosurf.Token(r),
	}
}

// Create a helper to parse and decode the postform to do the following:
//  1. call r.ParseForm() on the current request
//  2. call app.formDecoder.Decode() to unpack the HTML form data to a target dest.
//  3. Check for a form.InvalidDecodererror error and trigger panic accordingly
//
// dst is the target destination that we want to decode the form data into
func (app *application) decodePostForm(r *http.Request, dst any) error {
	// add data in POST request bodies to r.PostForm map.
	//  NOTE this works the same for PUT and PATCH requests
	err := r.ParseForm()
	if err != nil {
		return err
	}

	// Decode takes a pointer to the snippetCreateForm struct and the current request
	err = app.formDecoder.Decode(dst, r.PostForm)
	if err != nil {
		var invalidDecoderError *form.InvalidDecoderError

		if errors.As(err, &invalidDecoderError) {
			panic(err)
		}

		return err
	}

	return nil
}

// Return true if the current rquest is from an authenticated user, false otherwise
func (app *application) isAuthenticated(r *http.Request) bool {
	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}

	return isAuthenticated
	// OLD: return app.sessionManager.Exists(r.Context(), "authenticatedUserID")
}
