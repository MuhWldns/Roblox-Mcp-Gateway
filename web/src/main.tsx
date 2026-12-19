import "./index.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router";
import { createAppRouter } from "./router";

const container = document.getElementById("root");
if (container) {
  const router = createAppRouter();
  createRoot(container).render(
    <StrictMode>
      {import.meta.env.VITE_WORKER_PREVIEW === "true" && (
        <div role="status" className="bg-amber-100 text-amber-950 text-center text-sm px-4 py-2">
          Cloudflare preview. Account services and the Studio relay are currently unavailable.
        </div>
      )}
      <RouterProvider router={router} />
    </StrictMode>,
  );
}
