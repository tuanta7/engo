import type { NextConfig } from "next";

const priceboardURL = process.env.PRICEBOARD_URL ?? "http://localhost:8080";
const backtesterURL = process.env.BACKTESTER_URL ?? "http://localhost:8090";

const nextConfig: NextConfig = {
  experimental: {
    agentFeedback: true,
  },
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  rewrites() {
    return [
      { source: "/api/ohlc", destination: `${priceboardURL}/api/ohlc` },
      { source: "/api/symbols", destination: `${priceboardURL}/api/symbols` },
      ...["/api/indicators", "/api/backtests", "/api/backtests/:id"].map(
        (path) => ({ source: path, destination: `${backtesterURL}${path}` }),
      ),
    ];
  },
};

export default nextConfig;
