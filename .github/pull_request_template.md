## Summary

<!-- Describe what this PR changes and why. -->

## Checklist

- [ ] PR title and non-merge commits follow [Conventional Commits](https://github.com/tabularium-orbis/choros/blob/main/CONTRIBUTING.md#commits-and-pr-titles)
- [ ] `gofmt -l .` returns no unformatted files
- [ ] `go vet ./...` passes
- [ ] `go test -race ./...` passes
- [ ] If `internal/gen/` or `internal/gen/data/` changed, ran `go generate ./...` and included updated `*_gen.go` files
- [ ] Added or updated unit tests for new or changed behavior
