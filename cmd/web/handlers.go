package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/j-1in/foodiary/internal/models"
	"github.com/j-1in/foodiary/internal/validator"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	userID, ok := app.sessionManager.Get(r.Context(), "authenticatedUserID").(int)
	if !ok || userID == 0 {
		// Not authenticated: show empty or prompt to log in
		data := app.newTemplateData(r)
		data.Restaurants = []models.Restaurant{}
		app.render(w, r, http.StatusOK, "home.tmpl", data)
		return
	}

	// Read sort params from query string
	sort := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")

	// Do not force defaults here. An empty sort/dir means "reset to normal".
	// The model will decide the default ordering when both are empty.

	restaurants, err := app.restaurants.LatestByUser(userID, sort, dir)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := app.newTemplateData(r)
	data.Restaurants = restaurants
	data.Sort = sort
	data.Dir = dir

	app.render(w, r, http.StatusOK, "home.tmpl", data)
}

func (app *application) restaurantView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	restaurant, err := app.restaurants.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	// Optionally ensure only owner can view; for now allow any authenticated user
	data := app.newTemplateData(r)
	data.Restaurant = restaurant

	app.render(w, r, http.StatusOK, "view.tmpl", data)
}

func (app *application) restaurantCreate(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = restaurantCreateForm{}
	app.render(w, r, http.StatusOK, "create.tmpl", data)
}

// form for creating a restaurant entry
// includes optional notes and rating (1-5)
type restaurantCreateForm struct {
	Name                string `form:"name"`
	Location            string `form:"location"`
	Notes               string `form:"notes"`
	Rating              int    `form:"rating"`
	validator.Validator `form:"-"`
}

func (app *application) restaurantCreatePost(w http.ResponseWriter, r *http.Request) {
	var form restaurantCreateForm

	if err := app.decodePostForm(r, &form); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Name), "name", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Name, 100), "name", "Must be 100 characters or less")
	form.CheckField(validator.MaxChars(form.Location, 100), "location", "Must be 100 characters or less")
	form.CheckField(validator.PermittedValue(form.Rating, 0, 1, 2, 3, 4, 5), "rating", "Must be between 0 and 5")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

	userID, _ := app.sessionManager.Get(r.Context(), "authenticatedUserID").(int)
	id, err := app.restaurants.Insert(userID, form.Name, form.Location, form.Notes, form.Rating)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Restaurant saved!")

	http.Redirect(w, r, fmt.Sprintf("/restaurant/view/%d", id), http.StatusSeeOther)
}

// existing auth handlers remain unchanged

type userSignupForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userSignupForm{}
	app.render(w, r, http.StatusOK, "signup.tmpl", data)
}

func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {
	var form userSignupForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Name), "name", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")
	form.CheckField(validator.MinChars(form.Password, 8), "password", "This field must be at least 8 characters long")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data)
		return
	}

	err = app.users.Insert(form.Name, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", "Email address is already in use")
			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Your signup was successful. Please log in.")
	http.Redirect(w, r, "/user/login", http.StatusSeeOther)
}

type userLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app *application) userLogin(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userLoginForm{}
	app.render(w, r, http.StatusOK, "login.tmpl", data)
}

func (app *application) userLoginPost(w http.ResponseWriter, r *http.Request) {
	var form userLoginForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data)
		return
	}

	id, err := app.users.Authenticate(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect")
			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	if err = app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}
	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)

	http.Redirect(w, r, "/restaurant/create", http.StatusSeeOther)
}

func (app *application) userLogoutPost(w http.ResponseWriter, r *http.Request) {
	if err := app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
	app.sessionManager.Put(r.Context(), "flash", "You've been logged out successfully!")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
