import "@testing-library/jest-dom/vitest";

// Mock the Wails runtime that's normally injected at app startup.
// Tests that need specific backend responses should override individual methods.
window.runtime = {
  EventsOn: () => () => {},
  EventsOff: () => {},
  WindowMinimise: () => {},
  WindowToggleMaximise: () => {},
  WindowClose: () => {},
  Quit: () => {},
};

window.go = {
  main: {
    App: new Proxy(
      {},
      {
        get: (_target, prop) => {
          // Return a function that resolves to undefined by default.
          // Tests override specific methods via mockInvoke.
          return (..._args: any[]) => Promise.resolve(undefined);
        },
      }
    ),
  },
};
