package library_test

import (
	"errors"
	"testing"

	"go.feluqa.numerimondes.com/media"
	"go.feluqa.numerimondes.com/media/library"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
)

func TestFolderLifecycleKeepsHierarchyValid(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{media.Provider()}, Drivers: []db.Driver{sqlite.Driver}}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()

	root, err := library.CreateFolder(ctx, "Root", nil)
	if err != nil {
		t.Fatal(err)
	}
	child, err := library.CreateFolder(ctx, "Child", &root.ID)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := library.CreateFolder(ctx, "Leaf", &child.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := library.UpdateFolder(ctx, root.ID, library.FolderUpdate{ParentID: &leaf.ID, ParentSet: true}); !errors.Is(err, library.ErrFolderCycle) {
		t.Fatalf("moving root under descendant error = %v, want ErrFolderCycle", err)
	}

	if err := library.DeleteFolder(ctx, child.ID); !errors.Is(err, library.ErrFolderNotEmpty) {
		t.Fatalf("deleting parent with child error = %v, want ErrFolderNotEmpty", err)
	}
	if err := library.DeleteFolder(ctx, leaf.ID); err != nil {
		t.Fatal(err)
	}
	if err := library.DeleteFolder(ctx, leaf.ID); !errors.Is(err, library.ErrFolderNotFound) {
		t.Fatalf("deleting missing folder error = %v, want ErrFolderNotFound", err)
	}
}
