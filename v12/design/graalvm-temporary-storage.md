# Graal development temporary storage

On 2026-11-03 the maintainer requested deletion of obsolete Able temporary
files to reclaim disk space. Rebuildable caches and abandoned test scratch are
disposable; retained source closures, toolchains, compiler binaries, raw timing
records, unsuccessful experiments and their evidence indexes are not caches.

The cleanup identified 46 Go build caches by their Go-generated README, then
used `go clean -cache` for each. This included the shared default cache, Able's
local `.gocache`, and old dedicated Graal build caches. Their preceding logical
size was approximately 268 GiB. The active development cache was excluded.
No Go module download cache or fuzz corpus was removed.

It also removed 153,079 recognized build/test scratch directories. Every file
and directory in each selected tree was older than 24 hours. Selection covered
abandoned Go build/link directories, JVM dynamic compilation directories and
ordinary test temporary directories. Current process references and references
from published performance records and the latest retained frame were checked
before deletion. Source repositories and the other projects listed by the
maintainer were outside this cleanup.

Free space increased from approximately 89 GiB to 236 GiB. Logical directory
sizes and actual recovered filesystem capacity differ. After cleanup, `/var/tmp`
was approximately 271 GiB and the shared/default and project-local Go caches
were approximately 114 MiB and 97 MiB respectively. Remaining fuzz/cache metadata
and newly created entries explain the nonzero cache sizes.

All 3,127 entries in the preceding qualified checkpoint's artifact index were
read and rehashed after deletion; none were missing or changed. The preceding
sealed frames and repository evidence files were not rewritten. Operational
inventories, deletion logs and the post-cleanup summary are retained in
`/var/tmp/able-graal-spawn-safe1/cleanup-*.json*`.

Two paths in an older live-input census pointed into the project Go cache.
Their generated live copies were deliberately cleared with that cache; their
frozen bytes remain intact. Subsequent source audits distinguish these two
obsolete generated paths from required live source instead of restoring cache
contents or rewriting the historical census.

For future work, use a private temporary root and Java temporary directory for
each validation frame. Keep native-Go and overlay build caches separate.
After recording source identities, binaries, logs and measurement evidence,
clear unused rebuild caches and ordinary scratch. Preserve explicitly retained
raw experiments and closed source inputs. Do not delete whole `able-graal-*`
directories based only on their age or name: many are evidence or dependencies
of a later source closure. Cache deletion requires rebuilding; it does not
invalidate the measurements of the binaries already retained.
