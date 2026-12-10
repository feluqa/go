package auth

import (
	"context"
	"fmt"
	"reflect"

	"go.feluqa.numerimondes.com/forms"
	lauth "go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// NewForModel configures the default flows for a conventional Laravel user
// model. The model must expose writable Name, Email and Password string fields;
// Phone is populated when the model defines it and phone collection is enabled.
// Laravel's configured user provider and mail transport are used for delivery.
//
// Registration persists the user and starts the session before the
// verification email is queued. If queuing that email fails, Register returns
// the delivery error (so the request fails) while the account remains created
// and signed in; the user can request a new verification link later. Password
// reset mail follows Laravel's broker instead: a failed delivery removes the
// token and is reported internally, while the forgot-password response stays
// uniform.
func NewForModel[U lauth.MustVerifyEmail]() *Config {
	return New().UseAdapters(Adapters{
		Register: registerWith[U](modelUserStore[U]{}, func(r *web.Request, user *U) error {
			return lauth.SendVerificationLinkWith(r, user, func(ctx context.Context, user *U, link string) error {
				return mail.To(mail.Addr((*user).EmailForVerification())).Queue(ctx, lauth.VerificationEmail{URL: link})
			})
		}),
		SendResetLink: LaravelResetLink[U](func(ctx context.Context, user *U, link string) error {
			return mail.To(mail.Addr((*user).EmailForVerification())).Queue(ctx, lauth.ResetPasswordEmail{URL: link})
		}),
		ResetPassword: LaravelResetPassword[U],
		VerifyEmail:   LaravelVerifyEmail[U],
	})
}

type modelUserStore[U lauth.MustVerifyEmail] struct{}

func (modelUserStore[U]) Create(ctx context.Context, data forms.Data) (*U, error) {
	var user U
	v := reflect.ValueOf(&user).Elem()
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("auth: user model must be a struct")
	}
	for _, name := range []string{"Name", "Email", "Password", "Phone"} {
		field := v.FieldByName(name)
		if !field.IsValid() && name == "Phone" {
			continue
		}
		if !field.IsValid() || !field.CanSet() || field.Kind() != reflect.String {
			return nil, fmt.Errorf("auth: user model requires writable string field %s", name)
		}
		key := map[string]string{"Name": "name", "Email": "email", "Password": "password", "Phone": "phone"}[name]
		field.SetString(data.String(key))
	}
	if err := model.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
