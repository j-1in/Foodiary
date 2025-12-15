package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/justinas/nosurf"
)

func commonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CSP to restrict where web page resources can be loaded from
		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com",
		)

		// Control what info is included in a Referer header when user navigates away
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")

		// Prevent browser from MIME-type sniffing content type of response
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking attakcs in older browsers that don't support CSP
		w.Header().Set("X-Frame-Options", "deny")

		// stop blocking cross-site scripting attacks for CSP compatibility
		w.Header().Set("X-XSS-Protection", "0")

		// Custom header
		w.Header().Set("Server", "Go")

		next.ServeHTTP(w, r)
	})
}

// Implement this middleware as a method against application to access handler dependencies
func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			ip     = r.RemoteAddr
			proto  = r.Proto
			method = r.Method
			uri    = r.URL.RequestURI()
		)

		app.logger.Info("received request", "ip", ip, "proto", proto, "method", method, "uri", uri)

		next.ServeHTTP(w, r)
	})
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// deferred fucntion that is ran in event of a panic as Go unwinds stack
		defer func() {
			// check if there has been a panic
			if err := recover(); err != nil {
				// setting this header on the response makes Go automatically close the
				// current connection after a response has been sent
				w.Header().Set("Connection", "close")
				// note that recover returns an any type; this is normalised into text as so
				app.serverError(w, r, fmt.Errorf("%s", err))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !app.isAuthenticated(r) {
			// Redirect to login page and return so no subsequent handlers the chain are executed
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
			return
		}

		// Set "Cache-Control: no-store" so that pages require authentication are not
		// stored in the users' browser cache (or other intermediary cache)
		w.Header().Add("Cache-Control", "no-store")

		next.ServeHTTP(w, r)
	})
}

// NoSurf middleware function that uses customised CSRF cookie with
// Secure, Path and HttpOnly attributes set.
func noSurf(next http.Handler) http.Handler {
	csrfHandler := nosurf.New(next)
	csrfHandler.SetBaseCookie(http.Cookie{
		HttpOnly: true,
		Path:     "/",
		Secure:   true,
	})

	return csrfHandler
}

func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Retrieve authenticatedUserID from session using GetInt().
		// If no value is found then call next handler in the chain and return
		id := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
		// NOTE: This returns the int zero value if no value is found
		if id == 0 {
			next.ServeHTTP(w, r)
			return
		}

		// Check if a user with that ID exists in the database
		exists, err := app.users.Exists(id)
		if err != nil {
			app.serverError(w, r, err)
			return
		}

		// User is authenticated and in the database, so update the request context
		// with new isAuthenticatedContextKey
		if exists {
			ctx := context.WithValue(r.Context(), isAuthenticatedContextKey, true)
			r = r.WithContext(ctx)
		}

		// Call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}

// NOTE: middleware onlyh recovers panics in the same goroutine which executed the recoverPanic
// middleware; for handlers that creates additional goroutines, panic recovery have to be implemented
// independently; e.g.
// func (app *application) myHandler(w http.ResponseWriter, r *http.Request) {
// 	...
// 	// spin up new goroutine to do background processing
// 	go func() {
// 		defer func() {
// 			if err := recover(); err != nil {
// 				app.logger.Error(fmt.Sprint(err))
// 			}
// 		}()

// 		doSomeBackgroundProcessing()
// 	}()

// 	w.Write([]byte("OK"))
// }
