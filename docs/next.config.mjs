import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createMDX } from 'fumadocs-mdx/next';

const withMDX = createMDX();
const projectRoot = path.dirname(fileURLToPath(import.meta.url));

/** @type {import('next').NextConfig} */
const config = {
  reactStrictMode: true,
  output: 'standalone',
  turbopack: { root: projectRoot },
  async rewrites() {
    return [
      {
        source: '/:path*.md',
        destination: '/llms.mdx/:path*.md',
      },
      {
        source: '/:path*.txt',
        destination: '/llms.mdx/:path*.txt',
      },
      {
        source: '/:path*',
        destination: '/docs/:path*',
      },
    ];
  },
  serverExternalPackages: ['@takumi-rs/core'],
};

export default withMDX(config);
