import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Dashboard from "./Dashboard";

const api = vi.hoisted(() => ({
  getDevices: vi.fn(),
  getStudios: vi.fn(),
  getConnectors: vi.fn(),
  getMeSnapshot: vi.fn(),
}));
vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  ...api,
}));

const device = {
  id: "device-1",
  name: "Studio PC",
  status: "active",
  online: true,
  hostname: "creator-pc",
  platform: "Windows",
  bridge_version: "1.0",
  last_heartbeat_at: null,
  official_mcp_state: "ready",
  reconnect_count: 0,
  last_error: null,
  created_at: "2026-01-01",
  updated_at: "2026-01-01",
};
const studio = {
  id: "session-1",
  device_id: "device-1",
  studio_id: "place-1",
  status: "active",
  started_at: "2026-01-01",
  ended_at: null,
};
const connector = {
  id: "grant-1",
  client_id: "client-1",
  client_name: "ChatGPT",
  scopes: ["studio:read"],
  resource: "/mcp",
  device_id: "device-1",
  studio_session_id: "session-1",
  created_at: "2026-01-01",
  revoked_at: null,
};

function renderDashboard() {
  return render(
    <MemoryRouter>
      <Dashboard />
    </MemoryRouter>,
  );
}

describe("Dashboard connection path", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    api.getDevices.mockResolvedValue({ devices: [device] });
    api.getStudios.mockResolvedValue({ studios: [studio] });
    api.getConnectors.mockResolvedValue({ connectors: [connector] });
    api.getMeSnapshot.mockResolvedValue({
      me: { user_id: "user-1", display_name: "Creator", trial: null },
      clock: { serverNowMs: null, receivedAtMs: 0 },
    });
  });

  it("shows ready only when an active connector matches the online PC and active Studio session", async () => {
    renderDashboard();
    expect(await screen.findByText("Your route is ready")).toBeTruthy();
    expect(screen.getByText("Ready")).toBeTruthy();
    expect(screen.getByText(/Linked to active Studio/)).toBeTruthy();
  });

  it("does not show ready when the connector points to another Studio session", async () => {
    api.getConnectors.mockResolvedValue({
      connectors: [{ ...connector, studio_session_id: "different-session" }],
    });
    renderDashboard();
    expect(await screen.findByText("Check the assistant route")).toBeTruthy();
    expect(screen.getByText("Setup needed")).toBeTruthy();
    expect(screen.getByText(/Route needs attention/)).toBeTruthy();
  });
});
