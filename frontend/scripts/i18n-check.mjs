#!/usr/bin/env node
/**
 * Verifies that every message catalog has the same keys, non-empty values and
 * matching {placeholder} names.
 */
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const LOCALES = ["en", "hu", "de"];
const BASELINE = "en";

function placeholders(value) {
  return [...value.matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort();
}

const catalogs = {};
const errors = [];

for (const locale of LOCALES) {
  const file = resolve(ROOT, "messages", `${locale}.json`);
  let parsed;
  try {
    parsed = JSON.parse(readFileSync(file, "utf8"));
  } catch (error) {
    errors.push(`${locale}: failed to read ${file}: ${error.message}`);
    continue;
  }
  if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
    errors.push(`${locale}: catalog must be a JSON object`);
    continue;
  }
  catalogs[locale] = parsed;
}

if (errors.length === 0) {
  const baseKeys = Object.keys(catalogs[BASELINE]).sort();
  for (const locale of LOCALES) {
    const catalog = catalogs[locale];
    const keys = Object.keys(catalog).sort();

    const missing = baseKeys.filter((key) => !keys.includes(key));
    const extra = keys.filter((key) => !baseKeys.includes(key));
    if (missing.length > 0) errors.push(`${locale}: missing keys: ${missing.join(", ")}`);
    if (extra.length > 0) errors.push(`${locale}: unexpected keys: ${extra.join(", ")}`);

    for (const key of baseKeys) {
      const value = catalog[key];
      if (typeof value !== "string") {
        errors.push(`${locale}.${key}: value must be a string`);
        continue;
      }
      if (value.trim() === "") {
        errors.push(`${locale}.${key}: translation is empty`);
        continue;
      }
      const expected = placeholders(catalogs[BASELINE][key]);
      const actual = placeholders(value);
      if (expected.join(",") !== actual.join(",")) {
        errors.push(
          `${locale}.${key}: placeholders {${actual.join("}, {")}} do not match ${BASELINE} {${expected.join("}, {")}}`,
        );
      }
    }
  }
}

if (errors.length > 0) {
  console.error("i18n:check failed:");
  for (const error of errors) console.error(`  - ${error}`);
  process.exit(1);
}

console.log(`i18n:check ok (${LOCALES.join(", ")}, ${Object.keys(catalogs[BASELINE]).length} keys)`);
