package content

import (
	"encoding/xml"
	"fmt"
	"io"
)

type URLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	XHTML   string       `xml:"xmlns:xhtml,attr"`
	URLs    []SitemapURL `xml:"url"`
}
type SitemapURL struct {
	Location string      `xml:"loc"`
	Links    []Alternate `xml:"http://www.w3.org/1999/xhtml link"`
}
type Alternate struct {
	Rel      string `xml:"rel,attr"`
	HrefLang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

func (i *Index) WriteSitemap(w io.Writer, baseURL string) error {
	set := URLSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml"}
	seen := map[string]bool{}
	for _, page := range i.pages {
		if seen[page.Path] {
			continue
		}
		seen[page.Path] = true
		translations := i.Translations(page)
		item := SitemapURL{Location: baseURL + page.Route}
		for _, alternate := range translations {
			item.Links = append(item.Links, Alternate{Rel: "alternate", HrefLang: alternate.Locale, Href: baseURL + alternate.Route})
		}
		set.URLs = append(set.URLs, item)
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	if err := encoder.Encode(set); err != nil {
		return fmt.Errorf("content: encode sitemap: %w", err)
	}
	return nil
}

// WriteCanonicalSitemap writes one stable URL per page for hosts that select
// the visitor's language with a cookie rather than a locale path prefix.
func (i *Index) WriteCanonicalSitemap(w io.Writer, baseURL string) error {
	set := URLSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	seen := map[string]bool{}
	for _, page := range i.pages {
		if page.RequestedLocale != i.defaultLocale || seen[page.Path] {
			continue
		}
		seen[page.Path] = true
		set.URLs = append(set.URLs, SitemapURL{Location: baseURL + page.Route})
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	if err := encoder.Encode(set); err != nil {
		return fmt.Errorf("content: encode canonical sitemap: %w", err)
	}
	return nil
}
