package mediaroutes

import (
	"io"
	stdmime "mime"
	"net/http"
	"path"

	formspkg "go.feluqa.numerimondes.com/forms"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	"go.laravel.com/web"
)

// uploadForm is the multipart body of upload and replace.
type uploadForm struct {
	File     *web.Upload `json:"file"`
	FolderID string      `json:"folderId"`
}

// uploaded reads the "file" part and the form's folderId.
func (c *mediaCall) uploaded() (uploadspkg.Incoming, map[string]any, error) {
	required := c.h.Invalid(formspkg.ValidationErrors{"file": {"The file field is required."}})
	form, err := c.r.Bind[uploadForm]()
	if err != nil || form.File == nil {
		return uploadspkg.Incoming{}, nil, required
	}
	if form.File.Size > c.h.Ingestor.Config.MaxBytes() {
		return uploadspkg.Incoming{}, nil, uploadspkg.NewRefusal(uploadspkg.ReasonTooLarge, nil)
	}
	file, err := form.File.Open()
	if err != nil {
		return uploadspkg.Incoming{}, nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, c.h.Ingestor.Config.MaxBytes()+1))
	if err != nil {
		return uploadspkg.Incoming{}, nil, err
	}
	fields := map[string]any{}
	if form.FolderID != "" && form.FolderID != "null" {
		fields["folderId"] = form.FolderID
	}

	return uploadspkg.Incoming{Data: data, Name: form.File.Name, Claimed: stdmime.TypeByExtension(path.Ext(form.File.Name))}, fields, nil
}

func (c *mediaCall) upload() (*web.Response, error) {
	file, fields, err := c.uploaded()
	if err != nil {
		return nil, err
	}
	data, err := c.validate(fields, map[string][]string{"folderId": folderIDRule})
	if err != nil {
		return nil, err
	}
	row, err := c.h.Ingestor.Create(c.ctx, file, optionalID(data["folderId"]), "", "", "")
	if err != nil {
		return nil, err
	}

	return web.JSON(mediapkg.ItemData(c.ctx, row)).WithStatus(http.StatusCreated), nil
}

func (c *mediaCall) replace(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	file, _, err := c.uploaded()
	if err != nil {
		return nil, err
	}
	if row, err = c.h.Ingestor.Replace(c.ctx, row, file); err != nil {
		return nil, err
	}

	return web.JSON(mediapkg.ItemData(c.ctx, row)), nil
}

func (c *mediaCall) importURL() (*web.Response, error) {
	data, err := c.validate(c.h.ReadInput(c.r), map[string][]string{
		"url":      {"required", "string"},
		"name":     {"nullable", "string", "max:255"},
		"folderId": folderIDRule,
	})
	if err != nil {
		return nil, err
	}
	row, err := c.h.Ingestor.ImportRow(c.ctx, mediapkg.MediaImport{
		URL:      data["url"].(string),
		FolderID: optionalID(data["folderId"]),
		Name:     data["name"].(string),
	})
	if err != nil {
		return nil, err
	}

	return web.JSON(mediapkg.ItemData(c.ctx, row)).WithStatus(http.StatusCreated), nil
}
