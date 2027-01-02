import { rules } from "@escarcelle/lint-config/eslint";

// ECMA-262 specifies a date string's parse only for its own three-digit form, so a wire
// instant goes through parseInstant: no Date.parse, and no new Date from anything but a
// number literal or parseInstant's answer.
const instantRule =
  "read a wire instant with parseInstant, never with Date.parse or new Date(text)";

export default [
  ...(await rules(import.meta.dirname)),
  {
    ignores: ["**/reports/**", "**/.stryker-tmp/**", "**/coverage/**"],
  },
  {
    files: ["src/httpwire/**/*.ts"],
    rules: {
      "no-restricted-syntax": [
        "error",
        {
          selector: "MemberExpression[object.name='Date'][property.name='parse']",
          message: instantRule,
        },
        {
          selector: "MemberExpression[object.name='Date'][property.value='parse']",
          message: instantRule,
        },
        {
          selector:
            "NewExpression:matches([callee.name='Date'], [callee.property.name='Date']) > .arguments:not(Literal[value=type(number)], CallExpression[callee.name='parseInstant'])",
          message: instantRule,
        },
      ],
    },
  },
];
