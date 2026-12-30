'use client';
import {
  SearchDialog,
  SearchDialogClose,
  SearchDialogContent,
  SearchDialogFooter,
  SearchDialogHeader,
  SearchDialogIcon,
  SearchDialogInput,
  SearchDialogList,
  SearchDialogOverlay,
} from 'fumadocs-ui/components/dialog/search';
import type { SharedProps } from 'fumadocs-ui/contexts/search';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { useMeilisearch } from 'fumadocs-core/search/client';
import { Meilisearch } from 'meilisearch';

const host = process.env.NEXT_PUBLIC_MEILISEARCH_HOST;
const searchKey = process.env.NEXT_PUBLIC_MEILISEARCH_SEARCH_KEY;
const client = host && searchKey && URL.canParse(host)
  ? new Meilisearch({ host, apiKey: searchKey })
  : undefined;

export default function CustomSearchDialog(props: SharedProps) {
  if (!client) return null;
  return <ConfiguredSearchDialog {...props} />;
}

function ConfiguredSearchDialog(props: SharedProps) {
  const { locale } = useI18n();
  const search = useMeilisearch({
    client: client!,
    indexName: 'docs',
    locale,
  });

  return (
    <SearchDialog {...search} {...props}>
      <SearchDialogOverlay />
      <SearchDialogContent>
        <SearchDialogHeader>
          <SearchDialogIcon />
          <SearchDialogInput />
          <SearchDialogClose />
        </SearchDialogHeader>
        <SearchDialogList />
        <SearchDialogFooter>
          <a
            href="https://www.meilisearch.com"
            rel="noreferrer noopener"
            className="ms-auto text-xs text-fd-muted-foreground"
          >
            Search powered by Meilisearch
          </a>
        </SearchDialogFooter>
      </SearchDialogContent>
    </SearchDialog>
  );
}
