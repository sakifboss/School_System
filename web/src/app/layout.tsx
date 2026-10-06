import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SchoolDesk | School Management",
  description: "A simple school management system",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
