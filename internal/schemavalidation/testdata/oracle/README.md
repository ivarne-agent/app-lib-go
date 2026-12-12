# Ajv oracle

`run.mjs` reproduces the validation the Altinn app frontend does with Ajv for every `../*.schema.json` fixture and writes
`../<name>.ajv.json` (plus `meta.json` here). Nothing is "re-implemented": `createValidator`, `getErrorTextKey`,
`getErrorParams`, `getErrorCategory`, `pointerToDotNotation`, `getRootElementPath` and the filter/message logic of
`deriveSchemaValidations` are copied from `Altinn/altinn-studio`
(`src/App/frontend/src/features/validation/schemaValidation/schemaValidationUtils.ts`, `.../SchemaValidation.tsx`,
`src/features/datamodel/notations.ts`, `src/utils/schemaUtils.ts`).

Same as the frontend: Ajv options `allErrors, coerceTypes, strict: false, strictTypes: false, strictTuples: false,
unicodeRegExp: false, code: { es5: true }, verbose: true`; `Ajv2020` when `$schema` contains `2020-12`, else Ajv (draft-07);
`ajv-formats`, `ajv-formats-draft2019`, plus `year` (`^\d{4}$`) and `year-month` (`^\d{4}-(0[1-9]|1[0-2])$`); the schema
is added as `schema` and validated with `validate("schema" + rootElementPath, structuredClone(data))`.
`getRootElementPath(schema, undefined)`: no data type is passed, so the `appLogic.classRef` lookup is never used.

Differences: schema files are parsed with `jsonc-parser` (the app backend accepts comments, trailing commas, BOM);
`window.logWarnOnce` is replaced by the `unhandledKeyword` flag on entries.

## Versions (exactly those resolved in the frontend's `yarn.lock`)

| package | version |
| --- | --- |
| ajv | 8.20.0 |
| ajv-formats | 3.0.1 |
| ajv-formats-draft2019 | 1.6.1 |
| jsonc-parser (only for reading the fixtures) | 3.3.1 |
| Node.js used to generate | v24.22.1 |

`ajv-errors` (3.0.0) is a frontend dependency but is not used by the validator: `errorMessage` is read by hand from
`error.parentSchema`.

## Regenerate

```sh
cd internal/schemavalidation/testdata/oracle
npm ci                  # installs into ./node_modules (git-ignored); or install elsewhere and set ORACLE_MODULES
node run.mjs            # ORACLE_MODULES=/path/to/node_modules node run.mjs
```

## Output format

`<name>.ajv.json`: `{ "<case name>": { "raw": [...], "frontend": [...] } }`.

- `raw`: every Ajv error (`instancePath`, `keyword`, `params`, `data`, `schemaPath`), `data` is the value after Ajv's
  in-place coercion. Sorted by `instancePath`, `keyword`, `schemaPath`, `params`.
- `frontend`: what `deriveSchemaValidations` keeps, one entry per validation: `field` (dot notation, `""` for the root;
  `~0`/`~1` are NOT unescaped), `keyword`, `textKey` (`validation_errors.<x>`), `param` (first message param, or `null`),
  `hasParam` (only present when the frontend adds `params`, even when its value is undefined/`null`), `category`
  (`Required` for `required`/`minItems`, else `Schema`), `errorMessageKey` (only when `error.parentSchema.errorMessage`
  was used; it is whatever the schema holds, so it can be an object), `unhandledKeyword` (keyword has no entry in
  `errorTypes`, e.g. `additionalProperties`, `uniqueItems`). Sorted by `field`, `keyword`, `param`.
- Schemas Ajv refuses (at `addSchema` or on first compile): `{ "compileError": "<message>" }`.
