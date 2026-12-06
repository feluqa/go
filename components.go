package feluqa

import (
	"io/fs"

	"go.feluqa.numerimondes.com/components"
)

type AttributeBag = components.AttributeBag
type Data = components.Data
type Slot = components.Slot
type ComponentSource = components.Source
type Library = components.Library

func FromAttributes(props, attrs AttributeBag, slot Slot) Data {
	return components.FromAttributes(props, attrs, slot)
}

func Bag(values ...any) (AttributeBag, error) { return components.Bag(values...) }
func Views() fs.FS                            { return components.Views() }
func ID(value any) string                     { return components.ID(value) }
func Trim(value any) string                   { return components.Trim(value) }
func Discover(sources ...ComponentSource) (*Library, error) {
	return components.Discover(sources...)
}
