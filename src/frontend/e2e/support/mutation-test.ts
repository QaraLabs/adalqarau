import { test as base, expect } from "@playwright/test";

type Cleanup = () => Promise<void>;

type RollbackRegistry = {
  add: (cleanup: Cleanup) => void;
};

export const test = base.extend<{ rollback: RollbackRegistry }>({
  rollback: [
    async ({ browserName: _browserName }, use) => {
      const cleanups: Cleanup[] = [];
      await use({
        add(cleanup) {
          cleanups.push(cleanup);
        },
      });

      const errors: unknown[] = [];
      for (const cleanup of [...cleanups].reverse()) {
        try {
          await cleanup();
        } catch (error) {
          errors.push(error);
        }
      }
      if (errors.length > 0) {
        throw new AggregateError(errors, "E2E rollback failed");
      }
    },
    { timeout: 180_000 },
  ],
});

export { expect };
