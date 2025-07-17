import type { Metadata } from "next";
import "./globals.css";
import { Inter } from "next/font/google";
import { APP_URL } from "@/constants/brand";

const inter = Inter({
  subsets: ["latin"],
});

export const metadata: Metadata = {
  metadataBase: new URL(APP_URL),
  title: "Digestify",
  description:
    "Paste a link or upload an audio/video file, and Digestify gives you an instant summary of the key points. Perfect for podcasts, lectures, interviews, and more.",
  openGraph: {
    title: "Digestify",
    description:
      "Paste a link or upload an audio/video file, and Digestify gives you an instant summary of the key points.",
    url: APP_URL, // TODO: replace with your actual domain
    siteName: "Digestify",
    images: [
      {
        url: "/og-image.png", // TODO: ensure this exists in /public
        width: 1200,
        height: 630,
        alt: "Digestify preview image",
      },
    ],
    locale: "en_US",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
    title: "Digestify",
    description:
      "Summarise videos and audio in seconds with Digestify. Upload files or paste links to get instant highlights.",
    images: ["/og-image.png"],
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={inter.className}>{children}</body>
    </html>
  );
}
