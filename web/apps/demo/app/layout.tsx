import type { Metadata } from "next";
import type { ReactNode } from "react";

import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";
import "@esplanade/ui/prose.css";

export const metadata: Metadata = {
  title: "Esplanade UI kit demo",
  description: "A showcase of Esplanade's monochrome UI components and Markdown prose styles.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
