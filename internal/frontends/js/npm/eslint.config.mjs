import { rules } from "@escarcelle/lint-config/eslint";

// Third-party source, kept byte for byte as scripts/vendor-unbash.ts writes it.
export default [{ ignores: ["src/vendor/**"] }, ...(await rules(import.meta.dirname))];
