package uploads

import (
	"errors"
	"fmt"
	"io"
	stdmime "mime"
	"os"
	"path/filepath"
)

// Incoming is file data after it has been read and before policy validation.
type Incoming struct {
	Data    []byte
	Name    string
	Claimed string
}

// File describes a local file to add to the media library.
type File struct {
	Path     string
	Body     io.Reader
	Name     string
	Mime     string
	Key      string
	FolderID *int64
	Alt      string
}

// ReadIncoming reads a local file description into memory, with a one-byte
// allowance beyond maxBytes so ValidateUpload can reject oversized content.
func ReadIncoming(in File, maxBytes int64) (Incoming, error) {
	name := in.Name
	if name == "" {
		name = filepath.Base(in.Path)
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		return Incoming{}, errors.New("media: AddMedia needs a Name or a Path")
	}
	body := in.Body
	if body == nil {
		if in.Path == "" {
			return Incoming{}, errors.New("media: AddMedia needs a Body or a Path")
		}
		file, err := os.Open(in.Path)
		if err != nil {
			return Incoming{}, fmt.Errorf("media: AddMedia: %w", err)
		}
		defer file.Close()
		body = file
	}
	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return Incoming{}, fmt.Errorf("media: AddMedia: %w", err)
	}
	claimed := in.Mime
	if claimed == "" {
		claimed = stdmime.TypeByExtension(filepath.Ext(name))
	}
	return Incoming{Data: data, Name: name, Claimed: claimed}, nil
}
