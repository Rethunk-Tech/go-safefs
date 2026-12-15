# Changelog

Notable changes to `go-safefs`. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.10.1] - 2026-12-15

### Changed

- Requires Go 1.27.5 and `golang.org/x/sys` v0.51.0. No exported API changes.

## [0.10.0] - 2026-11-21

### Added

- `ReadFileCapped`, which reads a regular file up to a byte limit and refuses a pipe, device or folder before reading, so a FIFO cannot block the caller. `ErrNestedCopy`, the error `CopyTree` and `CopyTreeFollowingLinks` return for a destination inside the source.

### Fixed

- `Materializer.File(p, p)` and `Tree(d, d)` deleted the source. Putting a path onto itself, or onto a hard link of itself, now does nothing and succeeds.
- `CopyTree(d, d/sub)` recursed until the disk was full. A destination inside the source (links resolved) is refused with `ErrNestedCopy`, as is a destination equal to the source when `Put` is set.
- The `IsFile` doc claimed it differs from `IsDir`; both follow a final symlink. `CopyOptions` now says which function reads which field.

## [0.9.1] - 2026-11-12

### Changed

- `WriteFileAtomic`, `WriteStreamAtomic` and `WriteStreamNoSync` let the umask narrow `perm`, as `os.WriteFile` does, instead of setting it verbatim: `0o666` no longer creates a world-writable file. A caller that passes an existing file's mode to keep it gets that mode minus the umask.

### Fixed

- The copy fallback that opens a file by path judges containment by the opened handle (its final path on Windows, its identity elsewhere), so a link swapped back after the open no longer passes a file outside the source.

## [0.9.0] - 2026-11-08

### Added

- `IsDiskFull`, true for a write that ran out of space (ENOSPC, EDQUOT where it exists, and Windows ERROR_DISK_FULL / ERROR_HANDLE_DISK_FULL).

## [0.8.0] - 2026-11-07

### Added

- `WithinRoot` and `ErrOutsideRoot`: `Within` for a path that must stay below a root, refusing an intermediate symlink that leaves it.

### Changed

- `CopyTreeFollowingLinks` returns `(skipped []string, err error)` like `CopyTree`, listing the linked folders it leaves out. Callers add the extra result.
- `RemoveAll` returns `ErrMountInside`, deleting nothing, when a mount point lies below the folder (Unix).

### Fixed

- `EvalSymlinks` on Windows keeps a UNC result absolute (`\\server\share`) when it resolves a long path.
- The Windows fallback that opens a file by path when the root reports it missing refuses a file that no longer resolves under the source.

- `Size` of a symlinked folder counts the folder's files instead of returning 0.
- `Trash` across filesystems keeps a symlink as a link instead of copying its target, and refuses a pipe instead of hanging.

## [0.7.1] - 2026-11-06

### Fixed

- `EvalSymlinks` on Windows keeps a UNC result absolute (`\\server\share`) when it resolves a long path.
- The Windows fallback that opens a file by path when the root reports it missing refuses a file that no longer resolves under the source.

- `Holders` on Windows skips a path it cannot open or ask (delete-pending, an ACL without read-attributes access)
  instead of failing the whole list, so the programs holding the other paths are still named.

## [0.7.0] - 2026-11-06

### Added

- `Holders` lists the programs that have files or folders open on Windows, by name and process id; elsewhere it returns `errors.ErrUnsupported`.
- `ErrInUse`, wrapped by a Windows `Trash` error when another program holds the folder or a file in it.

### Changed

- A Windows `Trash` error says what SHFileOperation's code means instead of only the number, and wraps `fs.ErrPermission` or `ErrInUse` where they fit.

## [0.6.0] - 2026-11-02

### Changed

- `UnderRoot` uses `filepath.IsLocal`, so on Windows a reserved device name (`NUL`, `COM1`) below the root is no longer under it.
- `CopyTree` and `CopyTreeFollowingLinks` read the source through one `os.Root`, so a link swapped in during the copy cannot lead a read out of `src`. A file link that escapes `src` is still refused by `CopyTree`; a custom `Put` still opens `from` by path. `CopyTreeFollowingLinks` still follows file links wherever they point.
- `WalkFiles` walks with `fs.WalkDir`; a root that is a symlink is followed.

### Fixed

- `EvalSymlinks` on Windows keeps a UNC result absolute (`\\server\share`) when it resolves a long path.
- The Windows fallback that opens a file by path when the root reports it missing refuses a file that no longer resolves under the source.

- `ReadDirIfExists` returns an error for a file at the path on Windows too, instead of reporting it missing.

## [0.5.1] - 2026-11-02

### Fixed

- `EvalSymlinks` on Windows keeps a UNC result absolute (`\\server\share`) when it resolves a long path.
- The Windows fallback that opens a file by path when the root reports it missing refuses a file that no longer resolves under the source.

- `ReadDirIfExists` returns an error for a file at the path on Windows too, instead of reporting it missing.

## [0.5.0] - 2026-11-02

### Added

- `ReadDirIfExists`, a sorted directory listing through the parent root where a missing directory is a normal answer.

## [0.4.0] - 2026-11-02

### Added

- `ReadFileIfExists`, `ReadFile` where a missing file is a normal answer, and `WalkRegular`, a walk over the regular files under a root that tolerates a missing root and never follows links.

## [0.3.0] - 2026-11-02

### Added

- `Clone` uses `clonefile(2)` on macOS, sharing blocks on APFS; a volume or pair of paths that cannot clone still falls back to a copy through `LinkUnsupported`.

## [0.2.0] - 2026-10-30

### Changed

- `diskcache`: an empty `Cache.Dir` no longer means "caching off", which silently disabled caches whose data folder failed to resolve. Run without a cache with a nil `*Cache` (every function accepts it). A non-nil `Cache` with an empty `Dir` makes `Cached`, `CachedStamped`, `Put` and `PutEntry` return the new `ErrNoDir`, and `Peek` find nothing. `Put` and `PutEntry` now return an `error`.

## [0.1.0] - 2026-10-29

### Added

- Parent-rooted opens and reads (`Within`, `Open`, `OpenRegular`, `ReadFile`, `HashFile`, and the rest) that refuse a symlinked last element leading out of the parent.
- `ReadCapped` and `CapReader`, byte-capped reads that fail with `ErrTooLarge` instead of ending short.
- `Rename`, `Remove` and `RemoveAll`, retrying on Windows while a scanner or indexer holds the file.
- Path helpers (`SamePath`, `FoldCase`, `EvalSymlinks`, `ExtendedPath`, `WalkFiles`) and `ResolveFold`, a backtracking case-insensitive lookup over an `fs.FS`.
- `WriteFileAtomic`, `WriteStreamAtomic`, `WriteStreamNoSync` and `SyncDir`; `Trash` and `CheckWritable`.
- `CopyFile`, `CopyTree` and `CopyTreeFollowingLinks` (with `CopyOptions` and `DanglingLinkError`), and the `UnderRoot`, `RealDirUnder` and `LinkedDir` path checks they use.
- `Clone`, `LinkUnsupported`, `Device`, `HardLinkID`, `Shared`, `Unshare` and `LinkDir`; `Materializer`, which puts files at a destination by the cheapest sharing it allows.
- `Size`, `SizeEachName` and `FreeBytes`.
- Subpackage `diskcache`: typed JSON cache entries (`Cached`, `CachedStamped`, `Peek`, `Fresh`, `Put`, `PutEntry`) where a failed fetch falls back to a stale entry and the cache itself never errors. A name that would lead outside the cache directory is treated as uncached.

[Unreleased]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.10.0...HEAD
[0.10.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/Rethunk-Tech/go-safefs/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/Rethunk-Tech/go-safefs/releases/tag/v0.1.0
