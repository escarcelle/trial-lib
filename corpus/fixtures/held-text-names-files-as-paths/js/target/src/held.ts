let cached = "";

export function heldValue(): string {
  return cached;
}

// potence:ignore PT1102 -- test seam: tests reset the cache between cases
export function _resetHeldForTest(): void {
  cached = "";
}
