export function plural(n: number, one: string, many = `${one}s`): string {
  return `${n.toLocaleString()} ${n === 1 ? one : many}`
}

export function day(value: string): string {
  return new Date(value).toLocaleDateString(undefined, { dateStyle: 'medium' })
}

export function dayRange(start: string, end: string): string {
  const [a, b] = [day(start), day(end)]
  return a === b ? a : `${a} to ${b}`
}

export function messageOf(err: unknown, fallback: string): string {
  // fetch reports an unreachable server as a TypeError with a browser-specific text.
  if (err instanceof TypeError) return 'No connection to the server. Check your network and try again.'
  return err instanceof Error && err.message ? err.message : fallback
}
