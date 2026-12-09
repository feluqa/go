package support

// Color is a semantic color of the client's theme. A color the host registered
// on the client (registerTableColor) is Color("brand"); each builder still
// checks the ones it takes at build time.
type Color string

// The client's built-in colors.
const (
	ColorPrimary Color = "primary"
	ColorSuccess Color = "success"
	ColorWarning Color = "warning"
	ColorDanger  Color = "danger"
	ColorInfo    Color = "info"
	ColorGray    Color = "gray"
	ColorMuted   Color = "muted"
)

// Size is a Tailwind size step: buttons take SizeSm to SizeLg, modals, filter
// forms and the page width the larger steps too.
type Size string

// Size steps.
const (
	SizeSm    Size = "sm"
	SizeMd    Size = "md"
	SizeLg    Size = "lg"
	SizeXl    Size = "xl"
	Size2xl   Size = "2xl"
	Size3xl   Size = "3xl"
	Size4xl   Size = "4xl"
	Size5xl   Size = "5xl"
	Size6xl   Size = "6xl"
	Size7xl   Size = "7xl"
	SizeFull  Size = "full"
	SizeProse Size = "prose"
)

// SortDirection orders a table column.
type SortDirection string

// Sort directions.
const (
	Asc  SortDirection = "asc"
	Desc SortDirection = "desc"
)

// Navigation is the shell's layout.
type Navigation string

// Navigation layouts; all of them collapse to a drawer on mobile.
const (
	NavSidebar       Navigation = "sidebar"
	NavTopbar        Navigation = "topbar"
	NavTopbarSidebar Navigation = "topbar-sidebar"
	NavRailSidebar   Navigation = "rail-sidebar"
)

// StylePreset is a component style from ui.shadcn.com/create: sizes, spacing,
// radii and shadows; colors stay in the host's CSS tokens.
type StylePreset string

// The shadcn styles.
const (
	StyleVega StylePreset = "vega"
	StyleNova StylePreset = "nova"
	StyleMaia StylePreset = "maia"
	StyleLyra StylePreset = "lyra"
	StyleMira StylePreset = "mira"
	StyleLuma StylePreset = "luma"
	StyleSera StylePreset = "sera"
	StyleRhea StylePreset = "rhea"
)

// ThemeMode is the theme before the visitor picks one.
type ThemeMode string

// Theme modes.
const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

// Density is the shell's spacing.
type Density string

// Densities.
const (
	DensityDefault Density = "default"
	DensityCompact Density = "compact"
)

func Strings[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}

	return out
}
