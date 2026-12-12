import type { Metadata } from "next";
import type { ReactNode } from "react";

import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";

export const metadata: Metadata = {
  title: "Esplanade — Device continuity for every platform",
  description:
    "Local-first file and photo transfer, clipboard sync, and device status across Windows, macOS, Linux, Android, and iOS.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
