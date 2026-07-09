## Summary

- 

## Validation

- [ ] `go vet ./...`
- [ ] `go test ./... -count=1 -timeout 30s`
- [ ] `go build ./...`
- [ ] Manual TUI smoke test, when UI or fixer behavior changed

## Safety checklist

- [ ] Inspector remains read-only
- [ ] Mutating behavior is explicit and documented
- [ ] No global Gatekeeper disable / signature removal surface was added
