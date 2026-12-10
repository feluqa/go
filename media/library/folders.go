package library

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
)

var (
	ErrFolderNotFound = errors.New("media: folder not found")
	ErrFolderCycle    = errors.New("media: moving folder would create a cycle")
	ErrFolderNotEmpty = errors.New("media: folder contains files or subfolders")
)

// FolderUpdate describes fields supplied when updating a folder. ParentSet
// distinguishes leaving the parent unchanged from moving the folder to root.
type FolderUpdate struct {
	Name      *string
	ParentID  *int64
	ParentSet bool
}

// CreateFolder inserts and returns a folder. Parent validation belongs to the
// HTTP/application boundary; the database foreign key remains authoritative.
func CreateFolder(ctx context.Context, name string, parentID *int64) (Folder, error) {
	now := time.Now().UTC()
	id, err := FoldersQuery().InsertGetID(ctx, db.Values{
		"name": name, "parent_id": parentID, "created_at": now, "updated_at": now,
	})
	if err != nil {
		return Folder{}, err
	}
	if id <= 0 {
		return Folder{}, errors.New("media: folder insert returned no id")
	}
	folder, found, err := FindFolder(ctx, id)
	if err != nil {
		return Folder{}, err
	}
	if !found {
		return Folder{}, errors.New("media: inserted folder could not be reloaded")
	}
	return folder, nil
}

// UpdateFolder applies a folder change atomically and rejects parent cycles.
func UpdateFolder(ctx context.Context, id int64, update FolderUpdate) (Folder, error) {
	var result Folder
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, found, err := FindFolder(ctx, id)
		if err != nil {
			return err
		}
		if !found {
			return ErrFolderNotFound
		}

		values := db.Values{}
		if update.Name != nil {
			values["name"] = *update.Name
		}
		if update.ParentSet {
			cycle, err := folderWouldCycle(ctx, id, update.ParentID)
			if err != nil {
				return err
			}
			if cycle {
				return ErrFolderCycle
			}
			values["parent_id"] = update.ParentID
		}
		if len(values) > 0 {
			values["updated_at"] = time.Now().UTC()
			if _, err := FoldersQuery().WhereEq("id", id).Update(ctx, values); err != nil {
				return err
			}
			current, found, err = FindFolder(ctx, id)
			if err != nil {
				return err
			}
			if !found {
				return ErrFolderNotFound
			}
		}
		result = current
		return nil
	})
	if err != nil {
		return Folder{}, err
	}
	return result, nil
}

// DeleteFolder removes an empty folder. The occupancy check and delete share a
// transaction so a concurrent upload or folder creation cannot race the check.
func DeleteFolder(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, found, err := FindFolder(ctx, id); err != nil {
			return err
		} else if !found {
			return ErrFolderNotFound
		}
		files, err := MediaQuery().WhereEq("folder_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		children, err := FoldersQuery().WhereEq("parent_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if files || children {
			return ErrFolderNotEmpty
		}
		_, err = FoldersQuery().WhereEq("id", id).Delete(ctx)
		return err
	})
}

func folderWouldCycle(ctx context.Context, id int64, parent *int64) (bool, error) {
	seen := map[int64]bool{}
	for parent != nil && !seen[*parent] {
		if *parent == id {
			return true, nil
		}
		seen[*parent] = true
		folder, found, err := FindFolder(ctx, *parent)
		if err != nil {
			return false, err
		}
		if !found {
			return false, ErrFolderNotFound
		}
		parent = folder.ParentID
	}
	return false, nil
}
