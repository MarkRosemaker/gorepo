`gorepo` is a Go package for tools that look after many Go repositories, such as
[`devtool`](https://github.com/MarkRosemaker/devtool), which updates every repository of a portfolio.

It opens a GitHub repository with [`ghrepo`](https://github.com/MarkRosemaker/ghrepo), so a `Repository` can pull,
commit, push and reach GitHub, and adds what a Go repository needs done:

- **Modules:** update the dependencies and tools, tidy, vendor, and list what `go.mod` requires.
- **Code:** `go fix`, `go vet` and `go generate`, formatting with `goimports` and `gofumpt`, and `golangci-lint`, with fixes if wanted.
- **Tests:** run them with the race detector and return the coverage as a number.

It runs the same commands a person would, and takes care of what gets in the way of a tool: a repository with no Go files
yet is not an error, a failed test run is cut down to what failed, and `golangci-lint` waits for another one on the same
machine to finish.
