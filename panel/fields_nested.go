package panel

import (
	"fmt"
	"mime/multipart"
	"regexp"
	"strconv"
	"strings"

	"go.feluqa.numerimondes.com/schemas"
)

// StoredFile is where an upload landed.
type StoredFile struct {
	Path string `json:"path"`
	URL  string `json:"url"`
}

// SaveUpload is custom storage for an upload: the file and its resolved config in, {path, url} out.
type SaveUpload func(ctx *Ctx, file *multipart.FileHeader, config map[string]any) (StoredFile, error)

// UploadField is a file upload to a storage disk.
type UploadField struct {
	FieldBase[*UploadField]
	MultipleValues[*UploadField]
	saveFn SaveUpload
}

// Upload is a file upload to a storage disk.
func (s *S) Upload(name string) *UploadField {
	f := &UploadField{}

	return build(f, &f.FieldBase, "upload", name, &f.MultipleValues)
}

// SaveUsing replaces the default storage.
func (f *UploadField) SaveUsing(fn SaveUpload) *UploadField {
	f.saveFn = fn

	return f
}

// SaveClosure is the custom storage, nil for the default.
func (f *UploadField) SaveClosure() SaveUpload { return f.saveFn }

// Accept is the accepted MIME types or extensions ("image/*", ".pdf").
func (f *UploadField) Accept(accept ...string) *UploadField {
	return f.Set("accept", strings.Join(accept, ","))
}

// Disk is the storage disk name (default "public").
func (f *UploadField) Disk(disk string) *UploadField { return f.Set("disk", disk) }

// Directory is the subdirectory the file is stored under (default "uploads").
func (f *UploadField) Directory(dir string) *UploadField { return f.Set("directory", dir) }

// Visibility is "public" (default) or "private".
func (f *UploadField) Visibility(visibility string) *UploadField {
	return f.Set("visibility", schemas.OneOf(visibility, []string{"public", "private"}, "upload visibility"))
}

// MaxSize is the max upload size in bytes (default 5 MiB).
func (f *UploadField) MaxSize(bytes int64) *UploadField { return f.Set("maxSize", bytes) }

// ConvertTo converts the stored image: webp, jpeg or png.
func (f *UploadField) ConvertTo(format string) *UploadField {
	return f.setImage("convertTo", schemas.OneOf(format, []string{"webp", "jpeg", "png"}, "convertTo format"))
}

// Quality is the encoder quality (1-100) of the converted image.
func (f *UploadField) Quality(q int) *UploadField { return f.setImage("quality", q) }

// MaxFiles caps the file count when multiple.
func (f *UploadField) MaxFiles(max int) *UploadField { return f.Set("maxFiles", max) }

// Reorderable allows drag-to-reorder when multiple.
func (f *UploadField) Reorderable(state ...bool) *UploadField {
	return f.Set("reorderable", flag(state))
}

// Crop opens a crop dialog before an image uploads, locked to one aspect ("16:9") or free.
func (f *UploadField) Crop(aspect ...string) *UploadField {
	if len(aspect) == 0 {
		return f.CropAspects("free")
	}

	return f.CropAspects(aspect[0])
}

// CropAspects offers a choice of aspects in the crop dialog, the first preselected.
func (f *UploadField) CropAspects(aspects ...string) *UploadField {
	crop := copyMap(f.cropOptions())
	crop["aspects"] = normalizeCropAspects(aspects)

	return f.setImage("crop", crop)
}

// CropCircle is a round crop mask (avatars); it defaults the aspect to 1:1.
func (f *UploadField) CropCircle(state ...bool) *UploadField {
	on := flag(state)
	current := f.cropOptions()
	if current == nil && !on {
		return f
	}
	crop := copyMap(current)
	if current == nil {
		crop["aspects"] = []string{"1:1"}
	}
	crop["shape"] = map[bool]string{true: "round", false: "rect"}[on]

	return f.setImage("crop", crop)
}

func (f *UploadField) cropOptions() map[string]any {
	image, _ := f.opts["image"].(map[string]any)
	crop, _ := image["crop"].(map[string]any)

	return crop
}

func (f *UploadField) setImage(key string, value any) *UploadField {
	image, _ := f.opts["image"].(map[string]any)
	image = copyMap(image)
	image[key] = value

	return f.Set("image", image)
}

var cropAspect = regexp.MustCompile(`^(?:free|\d+(?:\.\d+)?:\d+(?:\.\d+)?)$`)

func normalizeCropAspects(aspects []string) []string {
	if len(aspects) == 0 {
		panic("panel: Upload.CropAspects needs at least one aspect")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, aspect := range aspects {
		value := strings.TrimSpace(aspect)
		if !cropAspect.MatchString(value) || zeroSide(value) {
			panic(fmt.Sprintf("panel: invalid crop aspect %q: use \"W:H\" (e.g. \"16:9\") or \"free\"", aspect))
		}
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}

	return out
}

func zeroSide(value string) bool {
	if value == "free" {
		return false
	}
	w, h, _ := strings.Cut(value, ":")
	wf, _ := strconv.ParseFloat(w, 64)
	hf, _ := strconv.ParseFloat(h, 64)

	return wf <= 0 || hf <= 0
}

// MediaField is a media-library picker; the value is an id or a list of ids.
type MediaField struct {
	FieldBase[*MediaField]
	MultipleValues[*MediaField]
}

// Media is a media-library picker; the value is an id or a list of ids.
func (s *S) Media(name string) *MediaField {
	f := &MediaField{}

	return build(f, &f.FieldBase, "media", name, &f.MultipleValues)
}

// Reorderable allows drag-to-reorder when multiple.
func (f *MediaField) Reorderable(state ...bool) *MediaField { return f.Set("reorderable", flag(state)) }

// Accept is the MIME types shown and uploadable in the picker, e.g. "image/*".
func (f *MediaField) Accept(mimes ...string) *MediaField { return f.Set("accept", mimes) }

// Variant is "inline" (default) or "preview"; single-select only.
func (f *MediaField) Variant(variant string) *MediaField {
	return f.Set("variant", schemas.OneOf(variant, []string{"inline", "preview"}, "media variant"))
}

// RepeaterField is rows of sub-fields; it may nest another repeater.
type RepeaterField struct {
	FieldBase[*RepeaterField]
}

// Repeater is rows of sub-fields; it may nest another repeater.
func (s *S) Repeater(name string) *RepeaterField {
	f := &RepeaterField{}

	return build(f, &f.FieldBase, "repeater", name)
}

// Fields are the sub-fields making up one row.
func (f *RepeaterField) Fields(fields ...Node) *RepeaterField {
	return f.Set("fields", toAnyList(fields))
}

// MaxItems caps the row count on the client.
func (f *RepeaterField) MaxItems(max int) *RepeaterField { return f.Set("maxItems", max) }

// MinItems is the client-enforced row floor.
func (f *RepeaterField) MinItems(min int) *RepeaterField { return f.Set("minItems", min) }

// DefaultItems seeds this many rows when the record has no key for the repeater.
func (f *RepeaterField) DefaultItems(count int) *RepeaterField { return f.Set("defaultItems", count) }

// DefaultItemCount is DefaultItems, 0 when unset.
func (f *RepeaterField) DefaultItemCount() int {
	count, _ := f.opts["defaultItems"].(int)

	return count
}

// Collapsible collapses each row to a one-line summary.
func (f *RepeaterField) Collapsible(state ...bool) *RepeaterField {
	return f.Set("collapsible", flag(state))
}

// Summary is the sub-field whose value titles a collapsed row.
func (f *RepeaterField) Summary(field string) *RepeaterField { return f.Set("summary", field) }

const defaultSearchLimit = 50

// RelationQuery is the records a relation picks from: (deps) → a query the panel's driver runs.
type RelationQuery func(ctx *Ctx, deps map[string]string) (any, error)

// RelationCreate saves a creatable relation's mini-form and returns the new row
// (with its key and label column). deps are the declared parents as the browser sent them.
type RelationCreate func(ctx *Ctx, validated map[string]any, deps map[string]string) (map[string]any, error)

// RelationField picks a related record by key, searching its label column.
type RelationField struct {
	FieldBase[*RelationField]
	Affixes[*RelationField]
	DatabaseRules[*RelationField]
	Dependencies[*RelationField]
	queryFn      RelationQuery
	limit        int
	createFn     RelationCreate
	createFields []Field
}

// Relation picks a related record by key, searching its label column.
func (s *S) Relation(name string) *RelationField {
	f := &RelationField{}
	build(f, &f.FieldBase, "relation", name, &f.Affixes, &f.DatabaseRules, &f.Dependencies)
	f.beforeWire = func(ctx *Ctx) error {
		if f.createFn != nil {
			f.opts["create"] = map[string]any{"fields": includedList(ctx, f.createFields)}
		}

		return nil
	}

	return f
}

// Searchable is type-ahead over the relation-search endpoint.
func (f *RelationField) Searchable(state ...bool) *RelationField {
	return f.Set("searchable", flag(state))
}

// LabelKey is the column used as the display label (default "name").
func (f *RelationField) LabelKey(column string) *RelationField { return f.Set("labelKey", column) }

// Query is the records to pick from, searched and capped by the endpoint.
func (f *RelationField) Query(fn RelationQuery) *RelationField {
	f.queryFn = fn

	return f
}

// SearchLimit caps how many rows the search endpoint returns (default 50).
func (f *RelationField) SearchLimit(max int) *RelationField {
	f.limit = max

	return f
}

// Creatable adds a "+ Create" mini-form; using saves the record, which becomes the value.
func (f *RelationField) Creatable(fields []Field, using RelationCreate) *RelationField {
	for _, field := range fields {
		if field.FieldName() == "deps" {
			panic(fmt.Sprintf("panel: relation %q: a Creatable field cannot be named \"deps\"", f.name))
		}
	}
	f.createFn = using
	f.createFields = fields

	return f
}

// QueryClosure is the relation query, nil when unset.
func (f *RelationField) QueryClosure() RelationQuery { return f.queryFn }

// CreateClosure is the creatable save closure, nil when not creatable.
func (f *RelationField) CreateClosure() RelationCreate { return f.createFn }

// CreateFields are the creatable mini-form's fields.
func (f *RelationField) CreateFields() []Field { return f.createFields }

// LabelColumn is LabelKey, "name" when unset.
func (f *RelationField) LabelColumn() string {
	if key, ok := f.opts["labelKey"].(string); ok && key != "" {
		return key
	}

	return "name"
}

// SearchLimitValue is SearchLimit, 50 when unset.
func (f *RelationField) SearchLimitValue() int {
	if f.limit > 0 {
		return f.limit
	}

	return defaultSearchLimit
}

// Embed is a block kind a richtext inserts as a card, edited in a modal form.
type Embed struct {
	kind, label, icon, summary string
	fields                     []any
}

// NewEmbed starts an embed of a kind: the kind written into every stored node.
func NewEmbed(kind string) *Embed {
	if kind == "" {
		panic("panel: an embed kind cannot be empty")
	}

	return &Embed{kind: kind}
}

// Label names the card, the insert menu entry and the modal; the kind by default.
func (e *Embed) Label(label string) *Embed {
	e.label = label

	return e
}

// Icon is the card and menu icon.
func (e *Embed) Icon(icon string) *Embed {
	e.icon = icon

	return e
}

// Summary is the field whose value is the card's one-line summary.
func (e *Embed) Summary(field string) *Embed {
	e.summary = field

	return e
}

// Fields is the modal form; Translatable on them is ignored and embeds do not nest.
func (e *Embed) Fields(nodes ...Node) *Embed {
	fields := toAnyList(nodes)
	for _, found := range collectAll(fields, isField) {
		field := found.(Field)
		if rt, ok := field.(*RichtextField); ok && len(rt.embeds) > 0 {
			panic(fmt.Sprintf("panel: richtext %q declares embeds inside an embed; embeds do not nest", rt.name))
		}
		off := false
		field.core().translatable = &off
	}
	e.fields = fields

	return e
}

// Kind is the embed kind.
func (e *Embed) Kind() string { return e.kind }

// LabelText is the label, the kind when unset.
func (e *Embed) LabelText() string {
	if e.label == "" {
		return e.kind
	}

	return e.label
}

// FieldList is the modal form's declared fields.
func (e *Embed) FieldList() []any { return e.fields }

// Wire implements Node.
func (e *Embed) Wire(ctx *Ctx) (any, error) {
	fields, err := materializeList(ctx, includedList(ctx, e.fields))
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"kind": e.kind, "label": e.LabelText(), "icon": nullable(e.icon),
		"summary": nullable(e.summary), "fields": fields,
	}, nil
}

// RichtextField is a Lexical rich-text editor; the value is the editor state.
type RichtextField struct {
	FieldBase[*RichtextField]
	embeds    []*Embed
	maxEmbeds int
}

// Richtext is a Lexical rich-text editor; the value is the editor state.
func (s *S) Richtext(name string) *RichtextField {
	f := &RichtextField{}

	return build(f, &f.FieldBase, "richtext", name)
}

// Placeholder is the empty-editor hint.
func (f *RichtextField) Placeholder(text string) *RichtextField { return f.Set("placeholder", text) }

// Embeds are the block kinds the editor inserts as cards, validated on save.
func (f *RichtextField) Embeds(embeds ...*Embed) *RichtextField {
	seen := map[string]bool{}
	for _, embed := range embeds {
		if seen[embed.kind] {
			panic(fmt.Sprintf("panel: richtext %q: embed kind %q is declared twice", f.name, embed.kind))
		}
		seen[embed.kind] = true
	}
	f.embeds = embeds

	return f.Set("embeds", embeds)
}

// MaxEmbeds is the server-side cap on embeds per document (at least 1).
func (f *RichtextField) MaxEmbeds(max int) *RichtextField {
	if max < 1 {
		panic(fmt.Sprintf("panel: richtext %q: MaxEmbeds must be at least 1, got %d", f.name, max))
	}
	f.maxEmbeds = max

	return f
}

// EmbedList is the declared embeds.
func (f *RichtextField) EmbedList() []*Embed { return f.embeds }

// MaxEmbedCount is MaxEmbeds, 0 when uncapped.
func (f *RichtextField) MaxEmbedCount() int { return f.maxEmbeds }

// FindEmbed is the embed of a kind, nil when undeclared.
func (f *RichtextField) FindEmbed(kind string) *Embed {
	for _, embed := range f.embeds {
		if embed.kind == kind {
			return embed
		}
	}

	return nil
}

// embedFields is every included field of every embed (walked by the registry, not the form).
func (f *RichtextField) embedFields() []any {
	out := []any{}
	for _, embed := range f.embeds {
		out = append(out, includedList(nil, embed.fields)...)
	}

	return out
}
