```sh
go get github.com/MarkRosemaker/gorepo
```

This updates a repository's dependencies, and pushes them if the tests still pass:

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/MarkRosemaker/ghrepo"
	"github.com/MarkRosemaker/gorepo"
)

func main() {
	if err := update(context.Background(), "MarkRosemaker", "gorepo"); err != nil {
		log.Fatal(err)
	}
}

func update(ctx context.Context, owner, name string) error {
	// the clone is made in repos/MarkRosemaker/gorepo, or reused where it is there
	s := gorepo.NewService(ctx, os.Getenv("GITHUB_TOKEN"),
		ghrepo.WithBaseDir("repos"), ghrepo.MakeDirAll, ghrepo.CloneGit)

	repo, err := s.NewRepository(ctx, owner, name)
	if err != nil {
		return err
	}

	if err := repo.Pull(ctx); err != nil {
		return err
	}

	if err := repo.UpdateDependencies(ctx); err != nil {
		return err
	}

	coverage, err := repo.GoTestCover(ctx)
	if err != nil {
		return err
	}

	log.Printf("%s: %.1f%% covered", repo, coverage)

	if err := repo.CommitAll("update dependencies"); err != nil {
		return err
	}

	return repo.Push(ctx)
}
```

`go` has to be installed, and so do `goimports`, `gofumpt` and `golangci-lint` for the methods named after them.
`UpdateDependencies` and `UpdateTools` always vendor; `SettleModules` does only where there is a `vendor` directory.
