import type { Metadata } from "next";
import type { ReactNode } from "react";

import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";

export const metadata: Metadata = {
  title: "Esplanade",
  description: "Device continuity for every platform.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
