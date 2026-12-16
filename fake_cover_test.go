package gorepo

import "testing"

func TestWithoutFake(t *testing.T) {
	const kept = "mode: atomic\n" +
		"example.com/lib/pkg/lib/client.gen.go:1.1,2.2 1 1\n" +
		"example.com/app/pkg/api/server.gen.go:1.1,2.2 1 0\n"

	profile := kept +
		"example.com/lib/pkg/lib/server.gen.go:1.1,2.2 1 0\n" +
		"example.com/lib/pkg/lib/fake.gen.go:1.1,2.2 1 0\n" +
		"example.com/lib/pkg/lib/libtest/client.gen.go:1.1,2.2 1 0\n"

	if got := string(WithoutFake([]byte(profile))); got != kept {
		t.Errorf("WithoutFake =\n%s\nwant\n%s", got, kept)
	}

	if got := string(WithoutFake([]byte(kept))); got != kept {
		t.Errorf("a profile without a fake changed:\n%s", got)
	}
}
