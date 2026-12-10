package auth

import (
	"context"
	"errors"
	"strings"
)

// PhoneOption describes whether registration collects a phone number and
// whether the number must be verified before the user is created.
type PhoneOption struct {
	enabled  bool
	required bool
	verifier Verifier
}

// Phone starts an opt-in phone registration configuration. The default auth
// configuration does not collect a phone number.
func Phone() PhoneOption { return PhoneOption{enabled: true} }

// Optional makes the phone field optional during registration.
func (p PhoneOption) Optional() PhoneOption {
	p.enabled = true
	p.required = false
	return p
}

// Required makes the phone field required during registration.
func (p PhoneOption) Required() PhoneOption {
	p.enabled = true
	p.required = true
	return p
}

// Verify requires a successful challenge before registration completes.
func (p PhoneOption) Verify(verifier Verifier) PhoneOption {
	p.enabled = true
	p.verifier = verifier
	return p
}

// Verification contains the challenge details a transport can expose to the
// verification page. The code itself is never included.
type Verification struct {
	Channel     string
	Target      string
	ChallengeID string
	ResendIn    int
}

type phoneVerificationStep struct{ verifier Verifier }

func (s *phoneVerificationStep) ID() string { return "auth.phone-verification" }

func (s *phoneVerificationStep) Needed(req *Request) bool {
	return req != nil && req.FlowID == "register"
}

func (s *phoneVerificationStep) Run(req *Request, state *State) (Outcome, error) {
	if req == nil || s.verifier == nil {
		return Outcome{}, errors.New("auth: phone verification requires a request and verifier")
	}
	if state == nil {
		state = &State{Values: map[string]any{}}
	}
	if state.Values == nil {
		state.Values = map[string]any{}
	}
	phone := strings.TrimSpace(stringValue(state.Values["phone"]))
	if phone == "" {
		return Outcome{Errors: map[string]string{"phone": message(req.Locale, "required", "This field is required.")}}, nil
	}
	challengeID := strings.TrimSpace(stringValue(state.Values["phone_challenge_id"]))
	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if challengeID == "" {
		id, err := startPhoneChallenge(s.verifier, ctx, phone, req.IP)
		if err != nil {
			if errors.Is(err, ErrResendCooldown) {
				return Outcome{Errors: map[string]string{"phone": message(req.Locale, "resend_wait", "Wait before requesting another code.")}}, nil
			}
			return Outcome{}, err
		}
		state.Values["phone_challenge_id"] = id
		return Outcome{Redirect: "/verify-phone", Verify: &Verification{Channel: "sms", Target: phone, ChallengeID: id, ResendIn: int(ResendCooldown.Seconds())}}, nil
	}
	code := strings.TrimSpace(stringValue(state.Values["phone_code"]))
	if code == "" {
		return Outcome{Errors: map[string]string{"phone_code": message(req.Locale, "invalid_code", "That verification code is invalid.")}}, nil
	}
	if err := checkPhoneChallenge(s.verifier, ctx, challengeID, code, req.IP, phone); err != nil {
		switch {
		case errors.Is(err, ErrChallengeExpired):
			return Outcome{Errors: map[string]string{"phone_code": message(req.Locale, "expired_code", "That verification code has expired.")}}, nil
		case errors.Is(err, ErrInvalidCode), errors.Is(err, ErrChallengeAttempts), errors.Is(err, ErrChallengeNotFound):
			return Outcome{Errors: map[string]string{"phone_code": message(req.Locale, "invalid_code", "That verification code is invalid.")}}, nil
		default:
			return Outcome{}, err
		}
	}
	state.Values["phone_verified"] = true
	delete(state.Values, "phone_challenge_id")
	delete(state.Values, "phone_code")
	return Outcome{}, nil
}

func startPhoneChallenge(verifier Verifier, ctx context.Context, target, ip string) (string, error) {
	if from, ok := verifier.(interface {
		StartFrom(context.Context, string, string) (string, error)
	}); ok {
		return from.StartFrom(ctx, target, ip)
	}
	return verifier.Start(ctx, target)
}

func checkPhoneChallenge(verifier Verifier, ctx context.Context, challengeID, code, ip, target string) error {
	if from, ok := verifier.(interface {
		CheckFrom(context.Context, string, string, string, string) error
	}); ok {
		return from.CheckFrom(ctx, challengeID, code, ip, target)
	}
	return verifier.Check(ctx, challengeID, code)
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

var _ Step = (*phoneVerificationStep)(nil)
