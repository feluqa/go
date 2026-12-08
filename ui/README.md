# Feluqa UI views

`feluqa.Run` registers these views automatically. The website shell is a Go `html/template` view at `feluqa::layouts.website`; no app-specific route or relative template path is needed.

A page extends the shell with native Go template blocks:

```gotemplate
{{template "feluqa::layouts.website" .}}
{{define "title"}}Services · Numerimondes{{end}}
{{define "content"}}
  <h1>Services</h1>
  {{template "feluqa::components.button" (dict "Label" "Contact" "Href" "/contact")}}
{{end}}
```

The built-in named HTML components are `feluqa::components.button`, `feluqa::components.card`, `feluqa::components.field`, and `feluqa::components.separator`. Their shared styles are included by the website shell; another layout can include `feluqa::components.styles` once in its head.

For trusted rich HTML passed into a card's `Content`, use `html/template.HTML` only for markup created by the application. Ordinary strings and attribute values remain escaped by Go's HTML template engine.
