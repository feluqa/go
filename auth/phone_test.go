package auth

import (
	"context"
	"testing"

	"go.feluqa.numerimondes.com/forms"
)

type phoneVerifierStub struct {
	startedTarget string
	checkedID     string
	checkedCode   string
	checkErr      error
}

type phoneVerifierFromStub struct {
	phoneVerifierStub
	checkedIP     string
	checkedTarget string
}

func (v *phoneVerifierFromStub) CheckFrom(_ context.Context, id, code, ip, target string) error {
	v.checkedID, v.checkedCode = id, code
	v.checkedIP, v.checkedTarget = ip, target
	return v.checkErr
}

func (v *phoneVerifierStub) Start(_ context.Context, target string) (string, error) {
	v.startedTarget = target
	return "challenge-1", nil
}

func (v *phoneVerifierStub) Check(_ context.Context, id, code string) error {
	v.checkedID, v.checkedCode = id, code
	return v.checkErr
}

func TestPhoneOptionRegistrationSchemaAndRequiredness(t *testing.T) {
	base := New()
	register := base.Flows()[1]
	if got := register.Schema(nil).Options["children"].([]any); len(got) != 4 {
		t.Fatalf("default registration unexpectedly has phone: %d fields", len(got))
	}

	optional := New().Phone(Phone().Optional()).Flows()[1]
	optionalFields := optional.Schema(nil).Options["children"].([]any)
	phoneField := optionalFields[2].(map[string]any)
	if phoneField["kind"] != "tel" || phoneField["name"] != "phone" || phoneField["options"].(map[string]any)["required"] != false {
		t.Fatalf("optional phone field = %#v", phoneField)
	}
	if got := validateRegister(&Request{Locale: "en"}, validRegistration(), Phone().Optional()); len(got) != 0 {
		t.Fatalf("optional phone rejected when absent: %#v", got)
	}
	if got := validateRegister(&Request{Locale: "en"}, validRegistration(), Phone().Required()); got["phone"] == "" {
		t.Fatalf("required phone accepted when absent: %#v", got)
	}
}

func TestPhoneVerificationStepStartsChecksAndHandlesFailures(t *testing.T) {
	verifier := &phoneVerifierStub{}
	step := &phoneVerificationStep{verifier: verifier}
	req := &Request{Context: context.Background(), FlowID: "register", IP: "192.0.2.5", Locale: "en"}
	state := &State{Values: map[string]any{"phone": " +15555550123 "}}
	out, err := step.Run(req, state)
	if err != nil || out.Redirect != "/verify-phone" || out.Verify == nil {
		t.Fatalf("challenge start = %#v, %v", out, err)
	}
	if verifier.startedTarget != "+15555550123" || out.Verify.ChallengeID != "challenge-1" || out.Verify.ResendIn != int(ResendCooldown.Seconds()) {
		t.Fatalf("verification data = %#v, target %q", out.Verify, verifier.startedTarget)
	}
	state.Values["phone_challenge_id"], state.Values["phone_code"] = "challenge-1", "123456"
	verifier.checkErr = ErrInvalidCode
	out, err = step.Run(req, state)
	if err != nil || out.Errors["phone_code"] == "" || state.Values["phone_verified"] == true {
		t.Fatalf("wrong code result = %#v, %v", out, err)
	}
	verifier.checkErr = ErrChallengeExpired
	out, err = step.Run(req, state)
	if err != nil || out.Errors["phone_code"] == "" {
		t.Fatalf("expired code result = %#v, %v", out, err)
	}
	verifier.checkErr = nil
	out, err = step.Run(req, state)
	if err != nil || out.Redirect != "" || state.Values["phone_verified"] != true {
		t.Fatalf("valid code result = %#v, state %#v, %v", out, state.Values, err)
	}
	if verifier.checkedID != "challenge-1" || verifier.checkedCode != "123456" {
		t.Fatalf("checked credentials = %q/%q", verifier.checkedID, verifier.checkedCode)
	}
}

func TestPhoneVerificationMapsAttemptLimitAndIgnoresOtherFlows(t *testing.T) {
	verifier := &phoneVerifierStub{checkErr: ErrChallengeAttempts}
	step := &phoneVerificationStep{verifier: verifier}
	if step.Needed(&Request{FlowID: "login"}) {
		t.Fatal("phone registration step ran for login")
	}
	out, err := step.Run(&Request{Context: context.Background(), FlowID: "register", Locale: "en"}, &State{Values: map[string]any{"phone": "123", "phone_challenge_id": "id", "phone_code": "code"}})
	if err != nil || out.Errors["phone_code"] == "" {
		t.Fatalf("attempt limit = %#v, %v", out, err)
	}
}

func TestPhoneVerificationPassesRequestIPAndCanonicalTargetToRateAwareVerifier(t *testing.T) {
	verifier := &phoneVerifierFromStub{}
	step := &phoneVerificationStep{verifier: verifier}
	req := &Request{Context: context.Background(), FlowID: "register", IP: "192.0.2.44", Locale: "en"}
	state := &State{Values: map[string]any{"phone": " +15555550123 ", "phone_challenge_id": "challenge-4", "phone_code": "123456"}}
	if _, err := step.Run(req, state); err != nil {
		t.Fatal(err)
	}
	if verifier.checkedID != "challenge-4" || verifier.checkedCode != "123456" || verifier.checkedIP != req.IP || verifier.checkedTarget != "+15555550123" {
		t.Fatalf("check arguments = id %q, code %q, IP %q, target %q", verifier.checkedID, verifier.checkedCode, verifier.checkedIP, verifier.checkedTarget)
	}
}

func validRegistration() forms.Data {
	return forms.Data{"name": "A", "email": "a@example.test", "password": "very-long-password", "password_confirmation": "very-long-password"}
}
