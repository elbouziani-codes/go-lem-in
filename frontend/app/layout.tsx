import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Lem-in | Ant farm simulator",
  description: "Visualize your lem-in colony, one turn at a time.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body>{children}</body></html>;
}
