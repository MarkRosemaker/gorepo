package gorepo

import (
	"path"
	"strings"
)

// WithoutFake is a coverage profile without the fake openapi-codegen -fake writes for a library's users to test
// with, which the library's own tests have no reason to run: fake.gen.go, the server.gen.go beside it, which the
// library has only for the fake, and the package <package>test below them. A server of an application's own, with no
// fake.gen.go beside it, stays.
func WithoutFake(profile []byte) []byte {
	lines := strings.SplitAfter(string(profile), "\n")

	// file is the file a line of the profile counts statements of: "dir/file.go:1.2,3.4 1 0"
	file := func(line string) string {
		name, _, _ := strings.Cut(line, ":")
		return name
	}

	faked := map[string]bool{} // the directories of the packages with a fake
	for _, line := range lines {
		if dir, name := path.Split(file(line)); name == "fake.gen.go" {
			faked[dir] = true
		}
	}

	if len(faked) == 0 {
		return profile
	}

	var b strings.Builder

	for i, line := range lines {
		dir, name := path.Split(file(line))
		parent, _ := path.Split(strings.TrimSuffix(dir, "/"))

		switch {
		case i == 0: // the mode line
		case faked[dir] && (name == "fake.gen.go" || name == "server.gen.go"):
			continue
		case faked[parent] && strings.HasSuffix(strings.TrimSuffix(dir, "/"), "test") && name == "client.gen.go":
			continue
		}

		b.WriteString(line)
	}

	return []byte(b.String())
}
