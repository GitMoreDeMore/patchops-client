/**
 * Configure mock backend responses for tests.
 *
 * Usage:
 *   mockInvoke({ GetFleetSummary: { total_instances: 5 } });
 *
 * Any method not in the map returns Promise.resolve(undefined).
 * Pass a function for dynamic behavior:
 *   mockInvoke({ GetPatchBaseline: (id: string) => ({ baseline_id: id }) });
 */
export function mockInvoke(handlers: Record<string, any>) {
  window.go.main.App = new Proxy(
    {},
    {
      get: (_target, prop: string) => {
        const handler = handlers[prop];
        if (handler === undefined) {
          return (..._args: any[]) => Promise.resolve(undefined);
        }
        if (typeof handler === "function") {
          return (...args: any[]) => Promise.resolve(handler(...args));
        }
        return () => Promise.resolve(handler);
      },
    }
  );
}

/**
 * Reset all mocked invocations back to default (everything returns undefined).
 */
export function resetInvoke() {
  mockInvoke({});
}
