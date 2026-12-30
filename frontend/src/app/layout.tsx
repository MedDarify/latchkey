import type { Metadata, Viewport } from "next";
import { Readex_Pro } from "next/font/google";
import { Providers } from "@/components/providers";
import { ArchShape } from "@/components/door";
import "./globals.css";

// One typeface for both scripts: the towns are written in Latin and in Arabic letters.
const readex = Readex_Pro({ subsets: ["latin", "arabic"], variable: "--font-readex" });

export const metadata: Metadata = {
  title: { default: "Latchkey, homes to rent in Morocco", template: "%s | Latchkey" },
  description: "Riads, sea houses, desert camps and cabins in nine towns of Morocco. The whole price from the start, a bill you can split with friends, and a door that opens with your phone.",
};
export const viewport: Viewport = { themeColor: [{ media: "(prefers-color-scheme: light)", color: "#ffffff" }, { media: "(prefers-color-scheme: dark)", color: "#0a1c16" }] };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={readex.variable} suppressHydrationWarning>
      <body className="font-sans">
        <ArchShape />
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
