# Data export

`internal/export` writes the final catalogs as JSON for libraries in other
languages. It produces two files:

- `choros-data-<tag>.tar.gz`: the catalogs and license texts.
- `choros-data-<tag>.tar.gz.sha256`: its checksum, in `sha256sum -c` format.

## Contents

| File | Contents |
|---|---|
| `manifest.json` | `schema_version`, `data_version` (the release tag), upstream revisions, and the SHA-256 and size of every other file |
| `countries.json` | `choros.All()`, including user-assigned codes such as `XK` |
| `currencies.json` | `currency.All()` |
| `subdivisions.json` | `subdivision.All()` |
| `holidays.json` | Every supported national and subdivision calendar |
| `LICENSE`, `NOTICE`, `LICENSES/`, `docs/data-licenses.md` | Terms and required attributions. Keep them with the data. |

Files are UTF-8 with everything under a `choros-data-<tag>/` directory. An absent field has no value: a country without `numeric`, for example, has no ISO numeric code.

`schema_version` increases when an existing reader could misread the files. New fields and files can appear without a new version.

## Reading the catalogs

- Code lookups trim surrounding space and ignore ASCII case. Other letters are never converted: `ß` is not `SS`.
- Name lookups ignore case and Latin diacritics. A country matches its name, official name and aliases.
- A subdivision also matches the name in brackets (`Cataluña` in `Catalunya [Cataluña]`) and the part before a bracket or comma (`Madrid` in `Madrid, Comunidad de`). Full names are tried first.
- `VED` and `VES` share the name “Bolívar Soberano”. When currencies share a name, choose the one with `countries`.
- `minor_units` follows CLDR where available and can differ from ISO 4217.

## Reading the calendars

- Each calendar is complete. A subdivision's calendar already includes the national holidays that apply there, so do not merge the two.
- `years` lists the covered years. **A year that is not listed has no data.** Report an error for it, never “no holiday”.
- `optional` holidays are working days. All other types are days off.
- `weekend` lists the country's CLDR weekend days.
- `date` is a civil date without a time zone.
- `status` separates `confirmed` dates from `calculated` and `provisional` ones.

## Building it locally

Run this from the repository root:

```sh
go run ./internal/export -version v1.20261228.1 -out dist
```

The version is only a label for the current checkout.
