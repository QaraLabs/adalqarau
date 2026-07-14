import { useQueryClient } from "@tanstack/react-query";
import { RouterContextProvider } from "@tanstack/react-router";
import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { getRouter } from "../../router";
import { getContext, Provider } from "./root-provider";

function QueryClientIdentity({ expected }: { expected: object }) {
  const queryClient = useQueryClient();

  return (
    <output data-testid="query-client-identity">
      {queryClient === expected ? "same" : "different"}
    </output>
  );
}

test("reuses one QueryClient for browser calls", () => {
  expect(getContext()).toBe(getContext());
});

test("uses the router context QueryClient in the React provider", async () => {
  const router = getRouter();
  const queryClient = router.options.context.queryClient;

  const screen = await render(
    <RouterContextProvider router={router}>
      <Provider>
        <QueryClientIdentity expected={queryClient} />
      </Provider>
    </RouterContextProvider>,
  );

  await expect
    .element(screen.getByTestId("query-client-identity"))
    .toHaveTextContent("same");
});
