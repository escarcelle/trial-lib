function sealed(value: unknown, context: ClassDecoratorContext): void {
  void value;
  void context;
}

// potence:ignore PT1002 -- The generator reads this value from source.
// pin: datasource=git-refs name=example-list
const listCommit = "v2";

// potence:ignore PT1002 -- Registered by name in the plugin table.
@sealed
class AboveDecorator {}

@sealed
// potence:ignore PT1002 -- Registered by name in the plugin table.
class BetweenDecoratorAndClass {}

@sealed // potence:ignore PT1002 -- Registered by name in the plugin table.
class TrailingDecorator {}

function tick(): number {
  return 1;
}

console.log(tick());
