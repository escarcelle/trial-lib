export function used(): void {}

export const banner = "// potence:ignore PT1002 -- written inside a string, so not a comment";

export const pattern = `/* ${String(1)} //potence:disable inside a template */`;

// potence:ignore PT1002 -- Called by name from the plugin loader.
function adjudicated(): void {
  callee();
}

function callee(): void {}

// potence:ignore PT1002 -- Kept for the next release.
export function stillUsed(): void {}

//potence:ignore PT1001 -- Kept for the next release.
function wrongCode(): void {}

// potence:ignore PT1002 -- A blank line separates it from the declaration.

function separated(): void {}

// potence:ignore PT1002
function reasonless(): void {}

/* potence:ignore PT1002 -- A block comment is not a directive. */
function inBlock(): void {}

export function entryHeld(): void {
  stillUsed();
}

function entryNamed(): void {}
