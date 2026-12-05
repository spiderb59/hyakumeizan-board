// Package admin serves the authenticated curation, quest, ingestion, and docs panel.
package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// LoginInput validates admin sign-in credentials.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

// Rules defines validation constraints for LoginInput.
func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// ShowLogin renders the admin login page.
func ShowLogin(_ *web.Request) *web.Response {
	return inertia.Render("Admin/Login", inertia.Props{
		"title": "Admin Login",
	})
}

// StoreLogin authenticates the admin user and starts a session.
func StoreLogin(r *web.Request) *web.Response {
	var form LoginInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/season-windows")
}

// DestroySession signs out the current admin user.
func DestroySession(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/login")
}
