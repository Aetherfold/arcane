# Native Windows agent investigation

The unmodified [Arcane agent at 0197a5c](https://github.com/getarcaneapp/arcane/tree/0197a5c27da1c71de52d268aa2027fa206de9e1e) cross-compiled on Linux as a Windows x86-64 console executable with Go 1.27.5. Enrolment, MCR connectivity and Windows service operation still need testing on Windows Server. This fork has no Windows release.

## Reproduce the build

In a POSIX shell from the repository root, run

```sh
cd backend
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags exclude_frontend -o ../arcane-agent.exe ./cmd/main.go
go version -m ../arcane-agent.exe
```

The [release configuration](.goreleaser.yaml#L64) includes a Windows AMD64 agent binary. The manager, CLI and Linux container image targets are unchanged. The review build omitted release metadata and signing. Its module list included Moby client v0.6.4 and go-winio v0.6.4.

## What the agent runs

The [tunnel](backend/pkg/agent/mux_agent.go#L40) dispatches permitted requests to [Arcane handlers](backend/internal/bootstrap/router_bootstrap.go#L61). Container start and restart use [Moby operations](backend/internal/container/service.go#L539). The agent also runs Compose and accesses local files, so the host OS still matters.

- [Docker host resolution](backend/pkg/startup/dockerhost.go#L13) preserves an explicit endpoint. The [Windows Moby client](https://github.com/moby/moby/blob/79882c46a6b504288b5f4123422209881a4c4fbd/client/client_windows.go#L12) includes a named pipe dialler.
- Linux build constraints isolate [identity changes](backend/pkg/startup/runtime_identity_linux.go) and [TCP user timeout handling](backend/pkg/httpx/socket_linux.go). Leave PUID and PGID unset for a native process.
- The [restore helper](backend/internal/volume/children/backup/children/restore/service.go#L367) still uses Unix commands. Verify network drivers, Compose paths and host disk reporting before enabling those features.

## Check the terminal

The [exec handler](backend/internal/container/service.go#L2675) uses the target container’s reported platform. A Linux manager can therefore open a terminal on a Windows agent. The agent needs container inspect access for the default and Auto choices.

| Selection | Windows container | Linux container |
| --- | --- | --- |
| Empty or the web default `/bin/sh` | `cmd.exe /D` | `/bin/sh` |
| Auto | Use `where.exe` to look for `pwsh.exe`, then `powershell.exe`, falling back to `cmd.exe` | Bash if present, otherwise sh |
| Other explicit executable | Passed through unchanged | Passed through unchanged |

On Windows, Auto requires `cmd.exe`. If the image omits `where.exe`, select the PowerShell executable with Custom. Test both a PowerShell image and a minimal image. Confirm that exiting PowerShell ends the session even with a nonzero exit code.

## First live check

1. Start with a disposable Windows Server VM running Mirantis Container Runtime and a manager at the matching revision. Record the OS build, MCR release and Docker API version.
2. Run the executable interactively with a writable working directory and a Windows identity authorised for the engine pipe. Set `ARCANE_AGENT=true`. Leave `DOCKER_HOST` unset to test the default `npipe:////./pipe/docker_engine` endpoint. Supply a fresh manager-issued `ARCANE_AGENT_TOKEN` privately. Keep the pipe local and credentials out of logs.
3. Verify enrolment, the selected host, inventory, inspect and logs. Try start, stop and restart on a disposable container. Compare each result to the local Docker client.
4. Before testing recreation, record how MCR returns `HostConfig.Binds`, `HostConfig.Mounts` and inspected mounts. Use disposable volumes with a known file and check the file and destination after each operation.
5. Once interactive operation is verified, test service startup, identity, working directory, recovery after reboot and graceful shutdown separately.

## Volume reproduction

In synthetic input, splitting a short volume specification such as `data:C:\AppData` at every colon misidentifies the destination. Arcane can retain a removed volume, and Kit can add a second mount when preserving a volume. Linux short syntax and Windows structured mounts passed as controls. Live MCR behaviour remains open.

Use the `fix/windows-volume-paths` branch in each fork. These checks exercise the two functions separately without contacting Docker. Each Windows short-form case is expected to fail before the corresponding fix. The tag keeps these diagnostics out of ordinary test runs.

| Fork | Command from the fork root |
| --- | --- |
| [Arcane](https://github.com/Aetherfold/arcane/tree/fix/windows-volume-paths) | `go test -tags=exclude_frontend,volumerepro -run '^TestRemovedVolumeDestination$' -v ./backend/internal/container` |
| [Kit](https://github.com/Aetherfold/arcane-kit/tree/fix/windows-volume-paths) | `go test -tags=volumerepro -run '^TestPreserveSingleVolumeDestination$' -v ./docker` |

Arcane currently consumes `kit.getarcane.app/docker` v0.4.2. Checking out the two forks side by side does not change that dependency. Test both fixes together with a local Go workspace override before proposing a dependency update. Move the cases into the existing regression suites as the fixes land.

This investigation and the two diagnostic tests were prepared with OpenAI Codex. Follow the [contribution guide](CONTRIBUTING.md) and [AI policy](AI_POLICY.md) before any upstream submission.
