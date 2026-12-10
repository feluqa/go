# platform

System, hardware, memory, and standard directory inspection for Feluqa
applications. The package uses the Go standard library only.

```go
info := platform.Current()           // OS, architecture, kernel, distribution
machine := platform.CurrentMachine() // hardware, CPU, firmware, disks, GPU
mem := platform.CurrentMemory()      // RAM, swap, page size
app, err := platform.UserDirs().ForApp("feluqa")
```

## Capabilities

| Capability | Linux | Windows | macOS | FreeBSD | Android | iOS |
| --- | --- | --- | --- | --- | --- | --- |
| Manufacturer & model | yes | yes | yes | yes | yes | yes |
| RAM & swap | yes | estimated swap | yes | yes | yes | total only |
| Boot mode (UEFI/BIOS) | yes | yes | no | no | partial | yes |
| Secure Boot | yes | yes | no | no | no | no |
| TPM, disks, CPU flags | yes | no | no | no | permission-dependent | no |
| Standard directories | XDG | Known Folders | Library | XDG | sandbox | sandbox |

All collection is best-effort. Permission errors, absent files, unsupported
commands, and unavailable platform APIs produce empty values or zero counters.
Hardware serial numbers, UUIDs, machine IDs, and MAC addresses are never read
or returned. Linux distribution detection uses `/etc/os-release`; hardware and
memory details use ordinary procfs and sysfs entries where available.

`Info.OS` and `Info.Architecture` match Go's `GOOS` and `GOARCH` values. Linux
distribution fields are empty when `/etc/os-release` is not accessible.
`MemoryInfo` counters are byte counts. `Free` is immediately unused RAM;
`Available` includes memory the OS can reclaim. `Dirs.ForApp` only resolves
paths; it does not create directories. Its app name must be a single portable
path component.

On Linux, desktop and server environments typically expose the broadest
hardware data. Containers, Android sandboxes, and iOS may hide host details.
The package does not infer missing values from network identifiers or perform
privileged probes.
