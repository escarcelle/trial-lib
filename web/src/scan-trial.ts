// Tries which form of a call GitHub's code scan accepts. It is never merged.
const address = new URLSearchParams(location.search).get("a") ?? "/";

/** Today's form. */
export function c01(): Promise<Response> {
  const url = new URL(address, location.href);
  return fetch(url, { mode: "same-origin", redirect: "error" });
}

/** Refuses another origin first. */
export function c02(): Promise<Response> {
  const url = new URL(address, location.href);
  if (url.origin !== location.origin) {
    throw new TypeError("another origin");
  }
  return fetch(url, { mode: "same-origin", redirect: "error" });
}

/** Builds the address from its own origin and the path alone. */
export function c03(): Promise<Response> {
  const url = new URL(address, location.href);
  return fetch(`${location.origin}${url.pathname}${url.search}`, {
    mode: "same-origin",
    redirect: "error",
  });
}
