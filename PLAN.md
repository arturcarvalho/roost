# roost — build plan

CLI that fetches configs from a GitHub repo and installs them on the current machine.

## Steps

- [x] 1. Init Go module + project structure
- [x] 2. Add dependencies (cobra, bubbletea, lipgloss)
- [x] 3. Implement `roost <owner/repo>` — clone repo to temp dir
- [x] 4. Detect OS, scan `configs/shared` + `configs/<os>`, list available configs
- [x] 5. Bubbletea multi-select menu
- [x] 6. Config destination resolver — query tool for path, fallback to known locations
- [x] 7. Copy selected configs to destination (overwrite)
- [x] 8. `--pick` flag for non-interactive use (e.g. from setup-sandbox.sh)
- [x] 9. Set up goreleaser
- [x] 10. Write curl-to-binary install.sh
- [x] 11. Update debian-sandbox setup-sandbox.sh to use roost

## Repo convention (what roost expects)

```
configs/
  shared/    # installed on any OS
  mac/       # macOS only
  linux/     # Linux only
```

No manifest file — folder structure is the spec.
