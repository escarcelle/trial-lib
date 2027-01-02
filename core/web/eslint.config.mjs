import { rules } from "@escarcelle/lint-config/eslint";

export default [
  ...(await rules(import.meta.dirname)),

  // The SHA-256 digest: fixed-size typed-array hot loops under
  // noUncheckedIndexedAccess. Every index is provably in range (the arrays are
  // allocated at their exact loop bounds), so the assertions carry no
  // information and the alternative is ~40 inline disables in one file.
  {
    files: ["src/keyenc/sha256.ts"],
    rules: {
      "@typescript-eslint/no-non-null-assertion": "off",
    },
  },
];
