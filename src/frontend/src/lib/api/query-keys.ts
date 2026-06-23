export function privateKey<const T extends readonly unknown[]>(...key: T) {
  return ["private", ...key] as const;
}

export function publicKey<const T extends readonly unknown[]>(...key: T) {
  return ["public", ...key] as const;
}
