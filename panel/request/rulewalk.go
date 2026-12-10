package request

// FormDefaultLocale and FormText expose the request's default locale and
// localized text to forms' rule collection.
func (c *Ctx) FormDefaultLocale() string { return c.DefaultLocale() }

// FormText translates a static string for forms' rule collection.
func (c *Ctx) FormText(text string) string { return c.Text(text) }
