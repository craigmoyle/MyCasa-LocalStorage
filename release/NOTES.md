# MyCasa-LocalStorage release notes

## v0.4.24

Security fixes.

## v0.4.23

Private data folders, stronger password storage, account-only shares and UI fixes.

## v0.4.22

Security and data-safety fixes.

## v0.4.21

Redundant code removed: nothing you used changes.

## v0.4.20: the request log no longer carries `?token=`

- The v2 router used Echo's default logger, which writes the whole request URI, so a token passed as `?token=` went into the
  journal. `route/logger.go` (as in MyCasa core) logs the path only and redacts `token|key|password|secret|authorization=`.
- The v1 (gin) router logs no requests in release mode. Outside it (`GIN_MODE`), CasaOS-Common's `WriteLog` logged the whole URL;
  it is replaced by the redacting logger.
- Tests: `route/logger_test.go` (failed on the old loggers first).

## v0.4.19: shell-command hardening (disk format / mount / umount)

### What was wrong
The service runs as root. Device paths and mount points from JSON bodies were pasted into `bash -c` strings
(`service/disk.go` `UmountUSB`, `MountDisk`, `service/storage.go` `CheckAndMountAll`, via `pkg/utils/command`).
Anyone holding an account token (every account is an admin, and the gateway forwards the routes) could run any
command as root with, for example:

- `DELETE /v1/disks/usb` with `{"mount_point":"/tmp/a;touch /tmp/pwned"}` (the directory only has to exist)
- `POST /v1/storage` with `{"path":"/dev/loop0","name":"x$(touch /tmp/pwned2)","format":false}`
- `PUT /v1/storage` with `{"path":"/dev/loop0p1","volume":"/mnt/y$(touch /tmp/pwned3)"}`

All three were reproduced on a clone of the replica running v0.4.18 (files created as root).
Also in the same code: `do_mount` in `local-storage-helper.sh` `eval`ed `blkid -o udev` output (a disk label is attacker
controlled), and nearly every variable in the helper was unquoted. `PUT /v1/storage` did not `return` after a failed
format, so it went on to mount (and, with an unchanged UUID, looped forever). Nothing stopped a format of the system disk.

### The fix
- `pkg/validate`: device paths must match `^/dev/[A-Za-z0-9._/-]+$`, be clean, have no `..`, and exist as a block
  device. Mount points must be clean absolute paths strictly below `/DATA`, `/mnt` or `/media`, without `..`, control or
  shell characters (letters of any script, digits, space and `._-+,@=:()` are allowed, because disk labels and models
  contain them), and no existing part of the path may be a symlink that leaves those roots.
- Mount and format/repartition accept only devices that `lsblk` lists (loop devices included). Format, repartition and
  delete-partition also refuse any device on a disk that has a mount outside the allowed roots (`/`, `/boot`,
  `/boot/efi`, swap ...), i.e. the system disk. Unmounting (`UmountPointAndRemoveDir`) refuses mount points outside the
  roots, so `/` or `/boot` can no longer be unmounted and removed.
- The routes validate first and answer 400 with the usual error JSON (reason in `data`); the service layer checks again.
  A wrong JSON type in `POST /v1/storage` is now a 400 instead of a panic.
- `command.Run(timeout, name, args...)` starts programs with an argument vector, a fixed `PATH`/`LC_ALL=C`
  environment and a timeout. `MountDisk` runs the constant script `source "$1" && do_mount "$2" "$3"` with the helper
  path, device and mount point as positional parameters; `UmountUSB` runs `udevil umount -f <mp>`;
  `pkg/mount`, `pkg/partition`, lsblk and smartctl calls use the same runner (`--` before positional arguments where
  the tool takes it).
- `do_mount` reads the filesystem type with `blkid -o value -s TYPE` instead of `eval`, quotes everything and uses `--`.
  The other helper functions are quoted too.
- Mount points derived from a disk's label or model, or from the `name` field, are sanitized (`validate.SanitizeName`);
  a `name` that would need sanitizing is rejected with 400.
- `PUT /v1/storage` returns after a failed format instead of continuing to mount.
- Tests: validators with hostile inputs, argv assertions with an injectable runner, route tests (400 and no program
  started), the format guards, and the real `do_mount` run against stub tools.

### Format confirmation (password)
The UI sends `password` in the format and umount bodies (`StorageItem.vue`), but the server ignores it: the commented-out
check compared an MD5 against `claims.Password`, and the JWT claims no longer carry a password (only `username`, `id`).
Restoring it needs a call to the user service to verify the password (and its global login rate limiter). Not done here;
the UI is unchanged and nothing new is required from it.

### Limits and behaviour changes
- Callers with constant strings (`USB_Start_Auto`, `USB_Stop_Auto`) still use the shell helper (`OnlyExec`).
  `OnlyExec` / `ExecResultStr` are marked as constant-string-only.
- `PUT /v1/storage` still unmounts a mounted data disk before formatting it (the UI's existing flow); only disks with
  system mounts are refused.
- Devices must be given by their lsblk path (`/dev/sdb1`), not a symlink such as `/dev/disk/by-id/...`.
- A mount point containing a character outside the list above (for example `'`, `;`, `&`) is rejected, including for
  `DELETE /v1/disks/usb` of a mount that something else created with such a name.
- The v2 `Mount` API (`POST /v2/local_storage/mount`) is not shell-based and unchanged apart from `--` before the
  positional arguments; it still lets an admin mount any source on any directory by design.
- `diskMap` (busy flags) is a plain map used by concurrent handlers (existing data race, not touched).
- Not verified: real USB/SATA disks, NTFS/exFAT mounts, the udevil automount path.
