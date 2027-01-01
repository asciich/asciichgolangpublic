# cveutils

CVE (Common Vulnerabilities and Exposures) related implementations.

`GetInformation` looks up a single CVE by its number and returns:

- a URL with more details,
- a short description,
- the best available CVSS score (including its source),
- the affected versions,
- the [CISA KEV](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) status (known to be exploited or not).

## Data sources

| Source | Used for |
|---|---|
| CVE.org record (CVE Record Format 5.x, `cveawg.mitre.org`) | Primary source: description, score, affected versions |
| NVD API 2.0 (`services.nvd.nist.gov`) | Fallback: used if the CVE.org record has no score or no affected versions. Affected ranges are taken from the CPE match fields `versionStartIncluding`, `versionStartExcluding`, `versionEndIncluding` and `versionEndExcluding` |
| CISA KEV catalog (JSON feed) | Exploitation status |

Score selection: CVSS v4.0, then v3.1, v3.0 and v2.0. Within one CVSS version the CNA wins over the ADPs (e.g. CISA-ADP). The source is always reported.

Failures of the NVD or KEV lookup are not fatal. They are reported as notes in the result. A CVE which does not exist at CVE.org returns an error.

## CLI

```bash
asciichgolangpublic security cve get-information CVE-2021-44228
asciichgolangpublic security cve get-information CVE-2021-44228 --json
```

Set the environment variable `NVD_API_KEY` to get higher rate limits at the NVD.

## Go usage

```golang
info, err := cveutils.GetInformation(ctx, "CVE-2021-44228", nil)
```

Import: `github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils`

## Sub packages

- [`genericcveutils`](genericcveutils/README.md): Parsing and formatting of in-memory data (no I/O).
- [`nativecveutils`](nativecveutils/README.md): Native Go implementation doing the HTTP requests.
- [`cveutilsoptions`](cveutilsoptions/README.md): Options for the functions.

## Examples

- [ExampleGetInformation](Example_GetInformation_test.go)
