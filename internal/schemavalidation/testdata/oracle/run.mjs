#!/usr/bin/env node
// Reproduces the Altinn app frontend's JSON schema validation (Ajv) for every fixture in ../*.schema.json and
// writes ../<name>.ajv.json. The ported functions are copied from altinn-studio (src/App/frontend/src):
//   features/validation/schemaValidation/schemaValidationUtils.ts  createValidator, getErrorTextKey, getErrorParams,
//                                                                    getErrorCategory
//   features/validation/schemaValidation/SchemaValidation.tsx      deriveSchemaValidations (filter + message)
//   features/datamodel/notations.ts                                pointerToDotNotation
//   utils/schemaUtils.ts                                           getRootElementPath
//
// Usage: ORACLE_MODULES=/path/to/node_modules node run.mjs   (default: ./node_modules next to this file)
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const modules = process.env.ORACLE_MODULES ?? path.join(here, 'node_modules');
const req = createRequire(path.join(modules, 'x.js'));
const Ajv = req('ajv').default ?? req('ajv');
const Ajv2020 = (req('ajv/dist/2020').default ?? req('ajv/dist/2020'));
const addFormats = req('ajv-formats').default ?? req('ajv-formats');
const addAdditionalFormats = req('ajv-formats-draft2019').default ?? req('ajv-formats-draft2019');
const { parse: parseJsonc } = req('jsonc-parser');

const testdata = path.resolve(here, '..');

// ---- schemaValidationUtils.ts (verbatim logic) ----------------------------------------------------------------------

function createValidator(schema) {
  const ajvOptions = {
    allErrors: true,
    coerceTypes: true,
    strict: false,
    strictTypes: false,
    strictTuples: false,
    unicodeRegExp: false,
    code: { es5: true },
    // Gives access to the data property
    verbose: true,
  };

  const ajv = schema.$schema?.includes('2020-12') ? new Ajv2020(ajvOptions) : new Ajv(ajvOptions);
  addFormats(ajv);
  addAdditionalFormats(ajv);
  ajv.addFormat('year', /^\d{4}$/);
  ajv.addFormat('year-month', /^\d{4}-(0[1-9]|1[0-2])$/);
  ajv.addSchema(schema, 'schema');
  return ajv;
}

const errorTypes = {
  minimum: { textKey: 'min', paramKey: 'limit' },
  exclusiveMinimum: { textKey: 'min', paramKey: 'limit' },
  maximum: { textKey: 'max', paramKey: 'limit' },
  exclusiveMaximum: { textKey: 'max', paramKey: 'limit' },
  minLength: { textKey: 'minLength', paramKey: 'limit' },
  maxLength: { textKey: 'maxLength', paramKey: 'limit' },
  pattern: { textKey: 'pattern', paramKey: 'pattern' },
  format: { textKey: 'pattern', paramKey: 'format' },
  type: { textKey: 'pattern', paramKey: 'type' },
  required: { textKey: 'required', paramKey: 'limit' },
  enum: { textKey: 'enum', paramKey: 'allowedValues' },
  const: { textKey: 'enum', paramKey: 'allowedValue' },
  multipleOf: { textKey: 'multipleOf', paramKey: 'multipleOf' },
  oneOf: { textKey: 'oneOf', paramKey: 'passingSchemas' },
  anyOf: { textKey: 'anyOf', paramKey: 'passingSchemas' },
  allOf: { textKey: 'allOf', paramKey: 'passingSchemas' },
  not: { textKey: 'not', paramKey: 'passingSchemas' },
  formatMaximum: { textKey: 'formatMaximum', paramKey: 'limit' },
  formatMinimum: { textKey: 'formatMinimum', paramKey: 'limit' },
  formatExclusiveMaximum: { textKey: 'formatMaximum', paramKey: 'limit' },
  formatExclusiveMinimum: { textKey: 'formatMinimum', paramKey: 'limit' },
  minItems: { textKey: 'minItems', paramKey: 'limit' },
  maxItems: { textKey: 'maxItems', paramKey: 'limit' },
};

function getErrorTextKey(error) {
  const errorType = errorTypes[error.keyword];
  const textKey = errorType ? errorType.textKey : error.keyword;
  return `validation_errors.${textKey}`;
}

// Differs from the frontend only in that window.logWarnOnce is replaced by the `warnings` set.
function getErrorParams(error, warnings) {
  const errorType = errorTypes[error.keyword];
  if (typeof errorType === 'undefined') {
    warnings.add(`Schema validation: Error message for ${error.keyword} not implemented`);
    return null;
  }
  const errorParams = error.params[errorType.paramKey];
  return Array.isArray(errorParams) ? errorParams.join(', ') : errorParams;
}

// ValidationMask.Required / ValidationMask.Schema reported by name.
function getErrorCategory(error) {
  switch (error.keyword) {
    case 'required':
    case 'minItems':
      return 'Required';
    default:
      return 'Schema';
  }
}

// ---- notations.ts ---------------------------------------------------------------------------------------------------

function pointerToDotNotation(p) {
  const newPath = [];
  for (const part of p.split('/')) {
    if (part === '') {
      continue;
    }
    if (part.match(/^\d+$/) && newPath.length > 0) {
      const lastPart = newPath[newPath.length - 1];
      newPath[newPath.length - 1] = `${lastPart}[${part}]`;
    } else {
      newPath.push(part);
    }
  }
  return newPath.join('.');
}

// ---- schemaUtils.ts -------------------------------------------------------------------------------------------------

const getRootElementPath = (schema, dataType) => {
  if (![null, undefined].includes(schema.info?.rootNode)) {
    return schema.info.rootNode;
  }
  if (schema.info?.meldingsnavn && schema.properties) {
    return schema.properties[schema.info.meldingsnavn]?.$ref || '';
  }
  const classRef = dataType?.appLogic?.classRef?.replace('Altinn.App.Models.', '');
  if (classRef && schema.$defs?.[classRef]) {
    return `#/$defs/${classRef}`;
  }
  if (classRef && schema.definitions?.[classRef]) {
    return `#/definitions/${classRef}`;
  }
  return '';
};

// ---- SchemaValidation.tsx: deriveSchemaValidations --------------------------------------------------------------------
// Returns the flat list of entries the frontend would create (it groups them by field; order within a field is kept).

function frontendFilter(errors) {
  const warnings = new Set();
  const out = [];
  for (const error of errors) {
    if (
      error.data == null ||
      error.data === '' ||
      error.keyword === 'required' ||
      error.keyword === 'oneOf' ||
      error.params?.type === 'null'
    ) {
      continue;
    }
    if (
      (error.keyword === 'formatMinimum' ||
        error.keyword === 'formatMaximum' ||
        error.keyword === 'formatExclusiveMinimum' ||
        error.keyword === 'formatExclusiveMaximum') &&
      !!errors.find((e) => e.keyword === 'format' && e.instancePath === error.instancePath)
    ) {
      continue;
    }

    const fieldSchema = error.parentSchema;
    const message = fieldSchema?.errorMessage ? { key: fieldSchema.errorMessage } : { key: getErrorTextKey(error) };
    const category = getErrorCategory(error);
    const errorParams = getErrorParams(error, warnings);
    if (errorParams !== null) {
      message.params = [errorParams];
    }
    const field = pointerToDotNotation(error.instancePath);

    const entry = {
      field,
      keyword: error.keyword,
      textKey: getErrorTextKey(error),
      param: message.params ? (message.params[0] ?? null) : null,
      category,
    };
    if (message.params) entry.hasParam = true;
    if (fieldSchema?.errorMessage) entry.errorMessageKey = message.key;
    if (!(error.keyword in errorTypes)) entry.unhandledKeyword = true;
    out.push(entry);
  }
  return out;
}

// ---- deterministic output -----------------------------------------------------------------------------------------

const j = (v) => JSON.stringify(v) ?? 'undefined';
const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

function rawError(e) {
  return {
    instancePath: e.instancePath,
    keyword: e.keyword,
    params: e.params,
    data: e.data,
    schemaPath: e.schemaPath,
  };
}

const sortRaw = (l) =>
  l.sort(
    (a, b) =>
      cmp(a.instancePath, b.instancePath) ||
      cmp(a.keyword, b.keyword) ||
      cmp(a.schemaPath, b.schemaPath) ||
      cmp(j(a.params), j(b.params)),
  );
const sortFrontend = (l) =>
  l.sort(
    (a, b) =>
      cmp(a.field, b.field) || cmp(a.keyword, b.keyword) || cmp(j(a.param), j(b.param)) || cmp(j(a.errorMessageKey), j(b.errorMessageKey)),
  );

function main() {
  const schemaFiles = fs.readdirSync(testdata).filter((f) => f.endsWith('.schema.json')).sort();
  const meta = {};
  for (const file of schemaFiles) {
    const name = file.replace(/\.schema\.json$/, '');
    const text = fs.readFileSync(path.join(testdata, file), 'utf8').replace(/^﻿/, '');
    const errs = [];
    // The app backend accepts comments and trailing commas in schema files, so the fixtures may contain them.
    const schema = parseJsonc(text, errs, { allowTrailingComma: true });
    const outFile = path.join(testdata, `${name}.ajv.json`);

    // dataType is not passed: getRootElementPath(schema, undefined), i.e. no classRef lookup.
    const rootElementPath = getRootElementPath(schema, undefined);
    const ajvClass = schema.$schema?.includes('2020-12') ? 'Ajv2020' : 'Ajv(draft-07)';
    let validator;
    let compileError = null;
    try {
      validator = createValidator(schema);
      const fn = validator.getSchema(`schema${rootElementPath}`);
      if (!fn) compileError = `getSchema(schema${rootElementPath}) returned undefined`;
    } catch (e) {
      compileError = e.message;
    }
    meta[name] = { ajvClass, rootElementPath, compileError };

    if (compileError !== null) {
      fs.writeFileSync(outFile, `${JSON.stringify({ compileError }, null, 2)}\n`);
      console.log(`${name}: COMPILE ERROR ${compileError.slice(0, 120)}`);
      continue;
    }

    const casesFile = path.join(testdata, `${name}.cases.json`);
    if (!fs.existsSync(casesFile)) {
      console.log(`${name}: compiled, no cases file`);
      continue;
    }
    const cases = JSON.parse(fs.readFileSync(casesFile, 'utf8'));
    const result = {};
    for (const c of cases) {
      if (c.name in result) throw new Error(`${name}: duplicate case name ${c.name}`);
      // Same call as deriveSchemaValidations (structuredClone of the form data).
      const valid = validator.validate(`schema${rootElementPath}`, structuredClone(c.data));
      const errors = valid ? [] : (validator.errors ?? []);
      result[c.name] = {
        raw: sortRaw(errors.map(rawError)),
        frontend: sortFrontend(frontendFilter(errors)),
      };
    }
    fs.writeFileSync(outFile, `${JSON.stringify(result, null, 2)}\n`);
    console.log(`${name}: ${cases.length} cases (${ajvClass}, rootElementPath=${JSON.stringify(rootElementPath)})`);
  }
  fs.writeFileSync(path.join(here, 'meta.json'), `${JSON.stringify(meta, null, 2)}\n`);
}

main();
