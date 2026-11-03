import { stringifySearchWith } from "@tanstack/react-router";

/**
 * The router's default serializer JSON-quotes any string that would parse as
 * JSON, so an ID kept as a string shows up as `?contract=%2224770457%22`.
 * This one writes a string that is the canonical form of a finite number
 * unquoted. The default parser reads it back as that number, and string
 * search fields accept it through `z.coerce.string()`. A string that does not
 * survive the number round trip, such as an integer beyond 2^53 or `"007"`,
 * keeps the default handling, so no value changes on the way back.
 */
const stringifyJsonSearchValue = stringifySearchWith(
  JSON.stringify,
  JSON.parse,
);

function isCanonicalNumber(value: string): boolean {
  const number = Number(value);
  return value !== "" && Number.isFinite(number) && String(number) === value;
}

export function stringifySearch(search: Record<string, unknown>): string {
  return stringifyJsonSearchValue(
    Object.fromEntries(
      Object.entries(search).map(([key, value]) => [
        key,
        typeof value === "string" && isCanonicalNumber(value)
          ? Number(value)
          : value,
      ]),
    ),
  );
}
