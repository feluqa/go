package sdk

import "fmt"

// PackageKind describes the structural role of a Feluqa repository or unit.
// Its JSON representation is the value of feluqa.type.kind in package.json.
type PackageKind string

const (
	PackageKindFramework PackageKind = "framework"
	PackageKindPackage   PackageKind = "package"
	PackageKindApp       PackageKind = "app"
	PackageKindCLI       PackageKind = "cli"
	PackageKindStarter   PackageKind = "starter"
)

var packageKinds = [...]PackageKind{
	PackageKindFramework,
	PackageKindPackage,
	PackageKindApp,
	PackageKindCLI,
	PackageKindStarter,
}

// ParsePackageKind parses a package.json feluqa.type.kind value.
func ParsePackageKind(value string) (PackageKind, error) {
	kind := PackageKind(value)
	if !kind.Valid() {
		return "", fmt.Errorf("unknown Feluqa package kind %q", value)
	}
	return kind, nil
}

// Valid reports whether kind is a supported Feluqa package kind.
func (kind PackageKind) Valid() bool {
	for _, candidate := range packageKinds {
		if kind == candidate {
			return true
		}
	}
	return false
}

// AllPackageKinds returns the supported package kinds in stable order.
func AllPackageKinds() []PackageKind {
	result := make([]PackageKind, len(packageKinds))
	copy(result, packageKinds[:])
	return result
}

// Target describes the primary runtime platform of a Feluqa unit.
type Target string

const (
	TargetWeb           Target = "web"
	TargetDesktop       Target = "desktop"
	TargetMobile        Target = "mobile"
	TargetServer        Target = "server"
	TargetCrossPlatform Target = "cross-platform"
)

var targets = [...]Target{TargetWeb, TargetDesktop, TargetMobile, TargetServer, TargetCrossPlatform}

// ParseTarget parses a package.json feluqa.type.target value.
func ParseTarget(value string) (Target, error) {
	target := Target(value)
	if !target.Valid() {
		return "", fmt.Errorf("unknown Feluqa target %q", value)
	}
	return target, nil
}

// Valid reports whether target is supported by Feluqa metadata.
func (target Target) Valid() bool {
	for _, candidate := range targets {
		if target == candidate {
			return true
		}
	}
	return false
}

// AllTargets returns the supported targets in stable order.
func AllTargets() []Target {
	result := make([]Target, len(targets))
	copy(result, targets[:])
	return result
}

// Category describes the ecosystem role or business domain of a Feluqa unit.
type Category string

const (
	CategoryCore          Category = "core"
	CategoryProduct       Category = "product"
	CategoryERP           Category = "erp"
	CategoryDocumentation Category = "documentation"
)

var categories = [...]Category{CategoryCore, CategoryProduct, CategoryERP, CategoryDocumentation}

// ParseCategory parses a package.json feluqa.type.category value.
func ParseCategory(value string) (Category, error) {
	category := Category(value)
	if !category.Valid() {
		return "", fmt.Errorf("unknown Feluqa category %q", value)
	}
	return category, nil
}

// Valid reports whether category is supported by Feluqa metadata.
func (category Category) Valid() bool {
	for _, candidate := range categories {
		if category == candidate {
			return true
		}
	}
	return false
}

// AllCategories returns the supported categories in stable order.
func AllCategories() []Category {
	result := make([]Category, len(categories))
	copy(result, categories[:])
	return result
}

// PackageLayer is the declared architecture level of a Feluqa unit.
type PackageLayer int

// Valid reports whether layer is between 0 and 6, inclusive.
func (layer PackageLayer) Valid() bool {
	return layer >= 0 && layer <= 6
}

// PackageType groups the structural kind, runtime target, ecosystem category,
// and optional architecture layer and discovery tags in feluqa.type.
type PackageType struct {
	Kind     PackageKind   `json:"kind"`
	Target   Target        `json:"target,omitempty"`
	Category Category      `json:"category"`
	Layer    *PackageLayer `json:"layer,omitempty"`
	Tags     []string      `json:"tags,omitempty"`
}

// Valid reports whether every declared value in the package type is supported.
func (packageType PackageType) Valid() bool {
	if !packageType.Kind.Valid() || !packageType.Category.Valid() {
		return false
	}
	if packageType.Target != "" && !packageType.Target.Valid() {
		return false
	}
	return packageType.Layer == nil || packageType.Layer.Valid()
}
