# Feluqa for Go

This Go module holds reusable Feluqa packages. The app imports them as
`feluqa/i18n` and `feluqa/simplesite`; the root `go.mod` points those imports at
this local module so changes are available immediately.

## SimpleSite pages

`simplesite` discovers `.vue` pages in an `fs.FS` and derives routes from their
paths. For example:

```text
resources/pages/index.go.vue       -> /
resources/pages/contact.go.vue     -> /contact
resources/pages/services.go.vue    -> /services
resources/pages/services/audit.vue -> /services/audit
```

The discovered component names and URLs are also returned for building links.

## I18n

`i18n` provides request locale middleware, locale lookup, translated values with
English fallback, and the `__t` and `locale` Go view helpers.
# go
