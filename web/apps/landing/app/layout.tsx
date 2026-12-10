import type { Metadata } from "next";
import type { ReactNode } from "react";
import "@esplanade/ui/tokens.css";

export const metadata: Metadata = {
  title: "Esplanade",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
