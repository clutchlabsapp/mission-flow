/**
 * The address the app is served under: "/" normally, or "/demo/" for the
 * browser demo on the website (vite build --base). Links the router doesn't
 * make itself start with it. Outside Vite, as in the unit tests, it is "/".
 */
export const base: string = import.meta.env?.BASE_URL ?? '/'
