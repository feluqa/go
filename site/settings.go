package site

import feluqaConfig "feluqa/config"

type Settings struct {
	Company       string
	Location      string
	Email         string
	Phone         string
	WhatsApp      string
	LinkedIn      string
	Instagram     string
	X             string
	ClientSpace   string
	CreateAccount string
	StaffLogin    string
	SettingsURL   string
	LegalURL      string
	PricingURL    string
	Copyright     string
	DefaultLocale string
	Locales       []string
	CanonicalURL  string
}

func FromConfig(config feluqaConfig.Config) Settings {
	locales := config.Strings("site.locales")
	return Settings{
		Company:       config.String("site.company.name"),
		Location:      config.String("site.company.location"),
		Email:         config.String("site.contact.email"),
		Phone:         config.String("site.contact.phone"),
		WhatsApp:      config.String("site.contact.whatsapp"),
		LinkedIn:      config.String("site.social.linkedin"),
		Instagram:     config.String("site.social.instagram"),
		X:             config.String("site.social.x"),
		ClientSpace:   config.String("site.links.client_space"),
		CreateAccount: config.String("site.links.create_account"),
		StaffLogin:    config.String("site.links.staff_login"),
		SettingsURL:   config.String("site.links.settings"),
		LegalURL:      config.String("site.links.legal"),
		PricingURL:    config.String("site.links.pricing"),
		Copyright:     config.String("site.copyright"),
		DefaultLocale: config.String("site.default_locale"),
		Locales:       locales,
		CanonicalURL:  config.String("site.canonical_url"),
	}
}
