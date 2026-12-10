package display

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
)

// Image is a read-only image, or a download link via AsLink.
type Image[C any] struct {
	render node.Renderer[C]
	node.Gate[C, *Image[C]]
	src, alt, caption, shape string
	asLink                   bool
}

// NewImage is a read-only image.
func NewImage[C any](render node.Renderer[C], src string) *Image[C] {
	d := &Image[C]{render: render, src: src}
	d.Gate.Bind(d)

	return d
}

// Alt is the image's alt text.
func (d *Image[C]) Alt(alt string) *Image[C] {
	d.alt = alt

	return d
}

// Caption is text below the image.
func (d *Image[C]) Caption(caption string) *Image[C] {
	d.caption = caption

	return d
}

// AsLink renders a download link instead of the image.
func (d *Image[C]) AsLink() *Image[C] {
	d.asLink = true

	return d
}

// Square gives the image sharp corners.
func (d *Image[C]) Square() *Image[C] {
	d.shape = "square"

	return d
}

// Circular crops the image to a circle.
func (d *Image[C]) Circular() *Image[C] {
	d.shape = "circular"

	return d
}

// Wire implements Node.
func (d *Image[C]) Wire(ctx C) (any, error) {
	options := map[string]any{"src": d.src}
	node.SetText(options, "alt", d.alt)
	node.SetText(options, "caption", d.caption)
	node.SetText(options, "shape", d.shape)
	if d.asLink {
		options["asLink"] = true
	}

	return d.render(ctx, "displayImage", options, "", nil)
}
