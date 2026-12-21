import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "Errandly: errands done in a city you're not in",
  description: "Post an errand in another city. A verified local student gets it done.",
};

const nav = [
  { href: "/tasks", label: "Errands" },
  { href: "/runner", label: "Runner view" },
];

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <head>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="" />
        {/* eslint-disable-next-line @next/next/no-page-custom-font */}
        <link
          rel="stylesheet"
          href="https://fonts.googleapis.com/css2?family=Atkinson+Hyperlegible:wght@400;700&family=Bricolage+Grotesque:opsz,wght@12..96,500;12..96,700;12..96,800&display=swap"
        />
      </head>
      <body className="min-h-screen antialiased">
        <header className="border-b border-line bg-white">
          <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-x-4 gap-y-2 px-5 py-4">
            <Link href="/" className="font-display text-2xl font-extrabold tracking-tight text-ink">
              errandly
            </Link>
            <nav className="flex items-center gap-1 text-[15px]">
              {nav.map((n) => (
                <Link
                  key={n.href}
                  href={n.href}
                  className="whitespace-nowrap rounded-md px-2 py-2 text-slate hover:bg-paper sm:px-3"
                >
                  {n.label}
                </Link>
              ))}
              <Link
                href="/tasks/new"
                className="ml-1 whitespace-nowrap rounded-md bg-ink px-3 py-2 font-bold text-white hover:bg-ink/90 sm:ml-2 sm:px-4"
              >
                Post an errand
              </Link>
            </nav>
          </div>
        </header>
        <main className="mx-auto max-w-5xl px-5 py-10">{children}</main>
      </body>
    </html>
  );
}
