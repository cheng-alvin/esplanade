import type { Metadata } from "next";
import type { ReactNode } from "react";

import "@esplanade/ui/tokens.css";
import "@esplanade/ui/reset.css";

export const metadata: Metadata = {
  title: "Esplanade UI kit demo",
  description: "An interactive showcase of every component in the Esplanade UI kit.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
