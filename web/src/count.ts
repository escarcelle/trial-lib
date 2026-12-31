/** Says how many there are of something: "1 file", "2 files". */
export function count(n: number, one: string, many = `${one}s`): string {
  if (n < 0) throw new RangeError("there cannot be fewer than none");
  return `${n.toString()} ${n === 1 ? one : many}`;
}
