import Link from 'next/link';

export default function HomePage() {
  return (
    <main className="mx-auto flex w-full max-w-4xl flex-col justify-center px-6 py-24">
      <p className="mb-3 text-sm font-semibold uppercase tracking-widest text-fd-muted-foreground">Developer documentation</p>
      <h1 className="text-4xl font-bold tracking-tight">Build with DartsBox</h1>
      <p className="mt-4 max-w-2xl text-lg text-fd-muted-foreground">
        Integrate with DartsBox sign-in and the read-only Platform API using Rauthy OAuth and scoped access tokens.
      </p>
      <div className="mt-8 flex flex-wrap gap-3">
        <Link href="/docs/quickstart" className="rounded-md bg-fd-primary px-5 py-3 font-medium text-fd-primary-foreground">OAuth quickstart</Link>
        <Link href="/docs/api" className="rounded-md border px-5 py-3 font-medium">API reference</Link>
      </div>
    </main>
  );
}
