# genericcveutils

Functions of [`cveutils`](../README.md) operating on in-memory data only (no file or network access):

- Validation of CVE ids.
- Parsing of CVE.org records (CVE Record Format 5.x), NVD API 2.0 responses and the CISA KEV catalog.
- Formatting of the result for humans and as JSON.

## Affected versions

The affected versions of a product are reported in three separate lists:

- `versions`: readable affected versions or ranges (e.g. `>= 2.0, < 2.3.1`).
- `fixedIn`: versions in which the issue is fixed (e.g. the Linux kernel CNA lists `5.10.252` for the 5.10 branch).
- `commitRanges`: affected git commit ranges (`versionType: git`). They are precise but not human readable. The human readable output only shows the number of ranges. The JSON output contains the full list.
