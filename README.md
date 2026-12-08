# killport

Small cross-platform CLI that finds and kills the process listening on a TCP port.
Uses only the Go standard library.

| OS            | Tools used          |
|---------------|---------------------|
| Linux / macOS | `lsof`, `ps`, `kill`|
| Windows       | `netstat`, `tasklist`, `taskkill` |

## Install

```bash
go install github.com/Reemesh123/killport@latest
```

Or build locally:

```bash
git clone https://github.com/Reemesh123/killport.git
cd killport
go build -o killport .
```

## Usage

```bash
killport 3000              # kill whatever listens on port 3000
killport --dry-run 3000    # only show PID and process name
```

Example output:

```
$ killport --dry-run 3000
[dry-run] would kill PID 48213 (node) on port 3000

$ killport 3000
killed PID 48213 (node) on port 3000
```

## Exit codes

- `0` success (or nothing was listening)
- `1` lookup or kill failed
- `2` invalid arguments

## Notes

- Processes are force-killed (`kill -9` / `taskkill /F`).
- If a process belongs to another user, run with `sudo` (Linux/macOS) or an Administrator shell (Windows).
- On non-English Windows, `netstat` may print a localized "LISTENING" string.

## Test

```bash
go test ./...
```
