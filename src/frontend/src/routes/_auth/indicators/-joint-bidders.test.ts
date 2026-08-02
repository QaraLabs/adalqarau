import fs from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, test } from "vitest";

test("triple rows render the third participant percentage", () => {
  const source = fs.readFileSync(
    fileURLToPath(new URL("./joint-bidders.tsx", import.meta.url)),
    "utf8",
  );

  expect(source).toMatch(
    /effectiveParticipantCount >= 3[\s\S]*accessorKey: "participant3Percentage"/,
  );
});
