package mediaroutes

import (
	"errors"
	"net/http"

	formspkg "go.feluqa.numerimondes.com/forms"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/web"
)

func (c *mediaCall) folders() (*web.Response, error) {
	rows, err := librarypkg.FoldersQuery().Select("id", "name", "parent_id").OrderBy("name").OrderBy("id").Get[librarypkg.Folder](c.ctx)
	if err != nil {
		return nil, err
	}

	return web.JSON(librarypkg.FolderItems(rows)), nil
}

func (c *mediaCall) createFolder() (*web.Response, error) {
	data, err := c.validate(c.h.ReadInput(c.r), map[string][]string{
		"name":     {"required", "string", "max:255"},
		"parentId": folderIDRule,
	})
	if err != nil {
		return nil, err
	}
	folder, err := librarypkg.CreateFolder(c.ctx, data["name"].(string), optionalID(data["parentId"]))
	if err != nil {
		return nil, err
	}

	return web.JSON(librarypkg.FolderItem(folder)).WithStatus(http.StatusCreated), nil
}

func (c *mediaCall) updateFolder(id int64) (*web.Response, error) {
	data, err := c.validate(c.h.ReadInput(c.r), map[string][]string{
		"name":     {"sometimes", "string", "max:255"},
		"parentId": append([]string{"sometimes"}, folderIDRule...),
	})
	if err != nil {
		return nil, err
	}
	update := librarypkg.FolderUpdate{}
	if name, ok := data["name"]; ok {
		text, _ := name.(string)
		update.Name = &text
	}
	if parent, ok := data["parentId"]; ok {
		update.ParentID = optionalID(parent)
		update.ParentSet = true
	}
	folder, err := librarypkg.UpdateFolder(c.ctx, id, update)
	if errors.Is(err, librarypkg.ErrFolderNotFound) {
		return c.missingFolder(nil)
	}
	if errors.Is(err, librarypkg.ErrFolderCycle) {
		return nil, c.h.Invalid(formspkg.ValidationErrors{"parentId": {c.ctx.Trans("media.errors.folder_cycle")}})
	}
	if err != nil {
		return nil, err
	}

	return web.JSON(librarypkg.FolderItem(folder)), nil
}

func (c *mediaCall) missingFolder(err error) (*web.Response, error) {
	if err != nil {
		return nil, err
	}

	return httpkit.JSONStatus(http.StatusNotFound, "Folder not found."), nil
}

// deleteFolder maps package policy errors onto the media HTTP API.
func (c *mediaCall) deleteFolder(id int64) (*web.Response, error) {
	err := librarypkg.DeleteFolder(c.ctx, id)
	if errors.Is(err, librarypkg.ErrFolderNotFound) {
		return c.missingFolder(nil)
	}
	if errors.Is(err, librarypkg.ErrFolderNotEmpty) {
		return httpkit.JSONStatus(http.StatusConflict, c.ctx.Trans("media.errors.folder_not_empty")), nil
	}
	if err != nil {
		return nil, err
	}

	return web.NoContent(), nil
}
