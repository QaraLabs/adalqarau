export function privateKey<const T extends readonly unknown[]>(...key: T) {
  return ["private", ...key] as const;
}
