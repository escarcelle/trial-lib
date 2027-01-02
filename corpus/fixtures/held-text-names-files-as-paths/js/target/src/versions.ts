let cached = "";

export function current(): string {
  return cached;
}

// potence:ignore PT1102 -- test seam: tests reset the cache between cases
export function _resetForTest(): void {
  cached = "";
}
