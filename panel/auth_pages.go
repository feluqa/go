package panel

import (
	"errors"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/support"
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registrationForm struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

const registrationPath = "register"

type forgotPasswordInput struct {
	Email string `json:"email"`
}

type resetPasswordInput struct {
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// installAuthPages gives a panel using its own /login route a complete built-in
// sign-in form. Password recovery is installed when the host connects its
// password broker and mail delivery through PasswordReset.
func (p *Panel) installAuthPages() {
	path, hasLoginRoute := p.loginPagePath()
	if hasLoginRoute && !hasPage(p.Pages, path) {
		p.Pages = append(p.Pages, p.loginPage(path))
	}
	if p.Registration != nil && !hasPage(p.Pages, registrationPath) {
		p.Pages = append(p.Pages, p.registrationPage())
	}
	if !hasLoginRoute {
		return
	}
	if p.PasswordReset == nil || p.PasswordReset.Send == nil || p.PasswordReset.Reset == nil {
		return
	}
	if !hasPage(p.Pages, "forgot-password") {
		p.Pages = append(p.Pages, p.forgotPasswordPage())
	}
	if !hasPage(p.Pages, "reset-password/{token}") {
		p.Pages = append(p.Pages, p.resetPasswordPage())
	}
}

func (p *Panel) loginPagePath() (string, bool) {
	path := strings.Trim(strings.TrimSpace(p.LoginPath), "/")
	prefix := strings.Trim(p.prefix(), "/")
	if prefix != "" {
		if !strings.HasPrefix(path, prefix+"/") {
			return "", false
		}
		path = strings.TrimPrefix(path, prefix+"/")
	}
	return path, path != ""
}

func hasPage(pages []*Page, path string) bool {
	for _, page := range pages {
		if page != nil && strings.Trim(page.Path, "/") == strings.Trim(path, "/") {
			return true
		}
	}
	return false
}

func (p *Panel) loginPage(path string) *Page {
	return &Page{
		Path: path, Title: "Sign in", Layout: "center", Public: true,
		Middleware: []web.Middleware{auth.RedirectIfAuthenticated{}},
		View: func(s *S, _ *PageCtx) (Node, error) {
			actions := []*ActionBuilder{s.Action("submit").Label("Sign in").Color(support.ColorPrimary).Submit()}
			if p.Registration != nil {
				actions = append(actions, s.Action("register").Label("Create account").URL(p.pageURL(registrationPath)).Link())
			}
			if p.PasswordReset != nil && p.PasswordReset.Send != nil && p.PasswordReset.Reset != nil {
				actions = append(actions, s.Action("forgot").Label("Forgot password?").URL(p.prefix()+"/forgot-password").Link())
			}
			return s.FormFor[loginInput]("login",
				s.Text("email").Label("Email").Required().Rules("email", "max:255"),
				s.Password("password").Label("Password").Required(),
				s.ActionsRow(actions...),
			).OnSubmit(func(ctx *ActionCtx, input loginInput) (actionspkg.Outcome, error) {
				key := "panel-login:" + strings.ToLower(strings.TrimSpace(input.Email)) + "|" + ctx.Request.IP()
				limit := rate.PerMinute(5)
				if _, err := rate.Check(ctx.Request, key, limit); err != nil {
					if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
						return nil, tooMany.On("email", "Too many sign-in attempts. Try again in :seconds seconds.")
					}
					return nil, err
				}
				if err := auth.Attempt(ctx.Request, strings.ToLower(strings.TrimSpace(input.Email)), input.Password, false); err != nil {
					if _, invalid := errors.AsType[*web.InputError](err); invalid {
						if err := rate.Hit(ctx.Request, key, limit); err != nil {
							return nil, err
						}
					}
					return nil, err
				}
				if err := rate.Clear(ctx.Request, key); err != nil {
					return nil, err
				}
				return actionspkg.Redirect(p.prefix() + "/"), nil
			}), nil
		},
	}
}

func (p *Panel) registrationPage() *Page {
	return &Page{
		Path: "register", Title: "Create account", Layout: "center", Public: true,
		Middleware: []web.Middleware{auth.RedirectIfAuthenticated{}},
		View: func(s *S, _ *PageCtx) (Node, error) {
			return s.FormFor[registrationForm]("registration",
				s.Text("name").Label("Name").Required().Rules("max:255"),
				s.Text("email").Label("Email").Required().Rules("email", "max:255"),
				s.Password("password").Label("Password").Required().Rules("min:12"),
				s.Password("password_confirmation").Label("Confirm password").Required(),
				s.ActionsRow(
					s.Action("submit").Label("Create account").Color(support.ColorPrimary).Submit(),
					s.Action("login").Label("Sign in instead").URL(p.LoginPath).Link(),
				),
			).OnSubmit(func(ctx *ActionCtx, input registrationForm) (actionspkg.Outcome, error) {
				if input.Password != input.PasswordConfirmation {
					return nil, Invalid(formspkg.ValidationErrors{"password_confirmation": {"The passwords do not match."}})
				}
				key := "panel-registration:" + ctx.Request.IP()
				limit := rate.PerMinute(3)
				if _, err := rate.Check(ctx.Request, key, limit); err != nil {
					if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
						return nil, tooMany.On("email", "Too many registration attempts. Try again in :seconds seconds.")
					}
					return nil, err
				}
				if err := rate.Hit(ctx.Request, key, limit); err != nil {
					return nil, err
				}
				input.Name = strings.TrimSpace(input.Name)
				input.Email = strings.ToLower(strings.TrimSpace(input.Email))
				if err := p.Registration(ctx.Request, RegistrationInput{
					Name: input.Name, Email: input.Email, Password: input.Password,
				}); err != nil {
					return nil, err
				}
				if err := auth.Attempt(ctx.Request, input.Email, input.Password, false); err != nil {
					return nil, err
				}
				return actionspkg.Redirect(p.prefix() + "/"), nil
			}), nil
		},
	}
}

func (p *Panel) forgotPasswordPage() *Page {
	return &Page{
		Path: "forgot-password", Title: "Forgot password", Layout: "center", Public: true,
		View: func(s *S, _ *PageCtx) (Node, error) {
			return s.FormFor[forgotPasswordInput]("forgot-password",
				s.Text("email").Label("Email").Required().Rules("email", "max:255"),
				s.ActionsRow(s.Action("send").Label("Send reset link").Color(support.ColorPrimary).Submit()),
			).OnSubmit(func(ctx *ActionCtx, input forgotPasswordInput) (actionspkg.Outcome, error) {
				if err := p.PasswordReset.Send(ctx.Request, strings.ToLower(strings.TrimSpace(input.Email))); err != nil {
					return nil, err
				}
				return actionspkg.NewEffects().Notify("If the address exists, a reset link has been sent."), nil
			}), nil
		},
	}
}

func (p *Panel) resetPasswordPage() *Page {
	return &Page{
		Path: "reset-password/{token}", Name: "password.reset", RouteName: "password.reset",
		Title: "Reset password", Layout: "center", Public: true,
		View: func(s *S, page *PageCtx) (Node, error) {
			token, _ := url.PathUnescape(page.Params["token"])
			return s.FormFor[resetPasswordInput]("reset-password",
				s.Text("email").Label("Email").Required().Rules("email", "max:255"),
				s.Password("password").Label("New password").Required().Rules("min:12"),
				s.Password("password_confirmation").Label("Confirm password").Required(),
				s.ActionsRow(s.Action("reset").Label("Reset password").Color(support.ColorPrimary).Submit()),
			).Record(resetPasswordInput{Email: page.Request.URL.Query().Get("email")}).OnSubmit(func(ctx *ActionCtx, input resetPasswordInput) (actionspkg.Outcome, error) {
				if input.Password != input.PasswordConfirmation {
					return nil, Invalid(formspkg.ValidationErrors{"password_confirmation": {"The passwords do not match."}})
				}
				if err := p.PasswordReset.Reset(ctx.Request, strings.ToLower(strings.TrimSpace(input.Email)), token, input.Password); err != nil {
					return nil, err
				}
				return actionspkg.Redirect(p.LoginPath), nil
			}), nil
		},
	}
}
