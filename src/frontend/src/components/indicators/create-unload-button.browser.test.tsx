import { expect, test, vi, beforeEach } from "vitest";
import { render } from "vitest-browser-react";
import { CreateUnloadButton } from "@/components/indicators/create-unload-button";
import { Indicator, UserRole } from "@/lib/api/proto";
import type { User } from "@/lib/api/proto";
import { setLocale } from "@/paraglide/runtime.js";

function createTestUser(role: UserRole) {
  return {
    $typeName: "auth.v1.User",
    username: "analyst",
    name: "Analyst",
    roles: [role],
    regions: [],
    telegramConnected: false,
    provider: "google",
    googleEmail: "analyst@example.com",
  } satisfies User;
}

const mocks = vi.hoisted(() => ({
  mutate: vi.fn(),
  auth: {
    user: undefined as unknown as User,
    isViewer: false,
  },
}));

vi.mock("@/lib/auth-context", () => ({
  useAuth: () => ({
    user: mocks.auth.user,
    isAuthenticated: true,
    isAdmin: false,
    isViewer: mocks.auth.isViewer,
    login: vi.fn(),
    logout: vi.fn(),
  }),
}));

vi.mock("@/lib/api/unloads", () => ({
  useCreateUnload: () => ({
    mutate: mocks.mutate,
    isPending: false,
  }),
}));

beforeEach(() => {
  setLocale("en", { reload: false });
  mocks.mutate.mockReset();
  mocks.auth.isViewer = false;
  mocks.auth.user = createTestUser(UserRole.USER);
});

test("does not render for viewer users", async () => {
  mocks.auth.isViewer = true;
  mocks.auth.user = createTestUser(UserRole.VIEWER);

  const screen = await render(
    <CreateUnloadButton
      indicator={Indicator.CONTRACT_SUM_INCREASE}
      page={3}
      year={2025}
    />,
  );

  expect(screen.container.textContent).toBe("");
});

test("submits the current page export payload", async () => {
  const screen = await render(
    <CreateUnloadButton
      indicator={Indicator.CONTRACT_SUM_INCREASE}
      page={3}
      year={2025}
      searchText="Acme"
      searchVariant="supplier"
    />,
  );

  await screen.getByRole("button", { name: "Export" }).click();
  await expect.element(screen.getByText("Request export")).toBeVisible();
  await screen.getByRole("button", { name: "Confirm" }).click();

  expect(mocks.mutate).toHaveBeenCalledWith(
    {
      indicator: Indicator.CONTRACT_SUM_INCREASE,
      author: "analyst",
      request: {
        page: 3,
        limit: 20,
        isFetchAll: false,
        year: 2025,
        searchText: {
          id: undefined,
          customer: undefined,
          supplier: "Acme",
        },
      },
    },
    expect.objectContaining({
      onSuccess: expect.any(Function) as unknown,
    }),
  );
});

test("submits an extended export payload and clamps page count", async () => {
  const screen = await render(
    <CreateUnloadButton
      indicator={Indicator.CONTRACT_SUM_INCREASE}
      page={7}
      year={2025}
    />,
  );

  await screen.getByRole("button", { name: "Export" }).click();
  await screen.getByLabelText("Extended").click();
  await screen.getByLabelText("Page count (max. 200):").fill("999");
  await screen.getByRole("button", { name: "Confirm" }).click();

  expect(mocks.mutate).toHaveBeenCalledWith(
    {
      indicator: Indicator.CONTRACT_SUM_INCREASE,
      author: "analyst",
      request: {
        page: 1,
        limit: 4000,
        isFetchAll: false,
        year: 2025,
        searchText: undefined,
      },
    },
    expect.objectContaining({
      onSuccess: expect.any(Function) as unknown,
    }),
  );
});
