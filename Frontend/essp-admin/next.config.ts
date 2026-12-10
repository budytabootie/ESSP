import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  cacheComponents: true,
  partialPrefetching: true,
  experimental: {
    // Dashboard pages are Client Components doing client-side data fetching, so
    // they can't export `instant`. Only validate segments that opt in, keeping
    // the dev overlay free of instant-navigation noise.
    instantInsights: { validationLevel: 'manual-warning' },
  },
  output: "standalone",
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
