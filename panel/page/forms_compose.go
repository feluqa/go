package page

import (
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"reflect"
)

// Date starts a date field.
func (s *PageBuilder) Date(name string) *formsview.DateField { return formsview.NewDate(name) }

// Datetime starts a date and time field.
func (s *PageBuilder) Datetime(name string) *formsview.DatetimeField {
	return formsview.NewDatetime(name)
}

// Time starts a time field.
func (s *PageBuilder) Time(name string) *formsview.TimeField { return formsview.NewTime(name) }

// Daterange starts a date range field.
func (s *PageBuilder) Daterange(name string) *formsview.DaterangeField {
	return formsview.NewDaterange(name)
}

// Radio starts a radio choice field.
func (s *PageBuilder) Radio(name string) *formsview.RadioField { return formsview.NewRadio(name) }

// CheckboxList starts a choice list rendered as checkboxes.
func (s *PageBuilder) CheckboxList(name string) *formsview.CheckboxListField {
	return formsview.NewCheckboxList(name)
}

// ToggleButtons starts a choice field rendered as buttons.
func (s *PageBuilder) ToggleButtons(name string) *formsview.ToggleButtonsField {
	return formsview.NewToggleButtons(name)
}

// InFilter starts a table filter matching the selected choices.
func (s *PageBuilder) InFilter(name string) *formsview.InFilterField {
	return formsview.NewInFilter(name)
}

// Select starts a select choice field.
func (s *PageBuilder) Select(name string) *formsview.SelectField { return formsview.NewSelect(name) }

// Upload starts a file upload field.
func (s *PageBuilder) Upload(name string) *formsview.UploadField { return formsview.NewUpload(name) }

// Media starts a media library picker.
func (s *PageBuilder) Media(name string) *formsview.MediaField { return formsview.NewMedia(name) }

// Repeater starts a repeated group of fields.
func (s *PageBuilder) Repeater(name string) *formsview.RepeaterField {
	return formsview.NewRepeater(name)
}

// Relation starts a relation picker.
func (s *PageBuilder) Relation(name string) *formsview.RelationField {
	return formsview.NewRelation(name)
}

// Richtext starts a rich text editor.
func (s *PageBuilder) Richtext(name string) *formsview.RichtextField {
	return formsview.NewRichtext(name)
}

// Text starts a single-line text field.
func (s *PageBuilder) Text(name string) *formsview.TextField { return formsview.NewText(name) }

// Textarea starts a multiline text field.
func (s *PageBuilder) Textarea(name string) *formsview.TextareaField {
	return formsview.NewTextarea(name)
}

// Password starts a password field.
func (s *PageBuilder) Password(name string) *formsview.PasswordField {
	return formsview.NewPassword(name)
}

// Slug starts a slug field.
func (s *PageBuilder) Slug(name string) *formsview.SlugField { return formsview.NewSlug(name) }

// Otp starts a one-time code field.
func (s *PageBuilder) Otp(name string) *formsview.OtpField { return formsview.NewOtp(name) }

// Number starts a numeric field.
func (s *PageBuilder) Number(name string) *formsview.NumberField { return formsview.NewNumber(name) }

// Slider starts a numeric slider.
func (s *PageBuilder) Slider(name string) *formsview.SliderField { return formsview.NewSlider(name) }

// Boolean starts a boolean field.
func (s *PageBuilder) Boolean(name string) *formsview.SimpleField { return formsview.NewBoolean(name) }

// Checkbox starts a checkbox field.
func (s *PageBuilder) Checkbox(name string) *formsview.SimpleField {
	return formsview.NewCheckbox(name)
}

// Colorpicker starts a color picker.
func (s *PageBuilder) Colorpicker(name string) *formsview.SimpleField {
	return formsview.NewColorpicker(name)
}

// Keyvalue starts a key and value field.
func (s *PageBuilder) Keyvalue(name string) *formsview.SimpleField {
	return formsview.NewKeyvalue(name)
}

// Tags starts a tag list field.
func (s *PageBuilder) Tags(name string) *formsview.SimpleField { return formsview.NewTags(name) }

// Form starts a form with its child nodes.
func (s *PageBuilder) Form(name string, children ...wire.Node) *formsview.FormBuilder {
	f := formsview.NewForm(name, children...)
	s.order = append(s.order, f)
	return register(s, kindForm, s.forms, name, f)
}

// FormFor registers a form whose input is checked against F.
func (s *PageBuilder) FormFor[F any](name string, children ...wire.Node) *formsview.FormBuilder {
	f := s.Form(name, children...)
	f.ExpectInput(reflect.TypeFor[F]())

	return f
}
