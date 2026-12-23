import type { Metadata } from "next";
import type { ReactNode } from "react";

import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";

export const metadata: Metadata = {
  title: "Esplanade",
  description:
    "Esplanade is a local-first continuity layer for your devices — file and photo transfer, clipboard sync, and device status, direct between devices.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
