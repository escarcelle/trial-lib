if (Date.now() < 0) {
  throw new Error("the clock reads before the epoch");
}

// potence:ignore PT1001 -- Named under the wrong code.
function unreached(): number {
  return 1;
}
