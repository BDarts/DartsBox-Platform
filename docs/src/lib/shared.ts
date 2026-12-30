import { createGetUrl } from 'fumadocs-core/source';

export const appName = 'DartsBox Platform Docs';
export const docsRoute = '/';
export const docsImageRoute = '/og';

// fill this with your actual GitHub info, for example:
export const gitConfig = {
  user: 'Fankhauser-Dominik',
  repo: 'docs.dartsbox.com',
  branch: 'main',
};

const getImageUrl = createGetUrl(docsImageRoute);

export function getPageImageUrl(page: { slugs: string[]; locale?: string }) {
  const segments = [...page.slugs, 'image.webp'];

  return { segments, url: getImageUrl(segments, page.locale) };
}
