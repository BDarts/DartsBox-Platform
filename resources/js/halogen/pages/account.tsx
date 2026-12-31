import type { CustomPageProps } from '@halogenhq/core';
import type { AccountProps } from '../account.schema';
import { useState, type FormEvent } from 'react';
import { router } from '@inertiajs/react';

/** The `Account` page, inside the panel's layout, which shows its title. */
export default function Account({ props }: CustomPageProps<AccountProps>) {
    const [locale, setLocale] = useState(props.preferences.locale);
    const [timezone, setTimezone] = useState(props.preferences.timezone);
    const [saving, setSaving] = useState(false);

    function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        router.put('/preferences', { locale, timezone }, { onFinish: () => setSaving(false) });
    }

    return (
        <div className="grid gap-6 lg:grid-cols-2">
            <section className="rounded-lg border bg-card p-6">
                <h2 className="text-lg font-semibold">Personal profile</h2>
                <dl className="mt-4 grid gap-4 text-sm">
                    <div><dt className="text-muted-foreground">Name</dt><dd>{props.name}</dd></div>
                    <div><dt className="text-muted-foreground">Email</dt><dd>{props.email || 'No verified email shared'}</dd></div>
                    <div><dt className="text-muted-foreground">Verification</dt><dd>{props.email_verified ? 'Verified by Rauthy' : 'Not verified'}</dd></div>
                </dl>
                <p className="mt-5 text-sm text-muted-foreground">Profile and contact details are provided by Rauthy. Editing them in Accounts is not available yet.</p>
            </section>
            <section className="rounded-lg border bg-card p-6">
                <h2 className="text-lg font-semibold">Preferences</h2>
                <form className="mt-4 grid gap-4" onSubmit={save}>
                    <label className="grid gap-1 text-sm">Language
                        <select className="rounded-md border bg-background px-3 py-2" value={locale} onChange={(event) => setLocale(event.target.value)}>
                            <option value="en">English</option><option value="de">Deutsch</option><option value="fr">Français</option><option value="it">Italiano</option>
                        </select>
                    </label>
                    <label className="grid gap-1 text-sm">Time zone
                        <input className="rounded-md border bg-background px-3 py-2" value={timezone} onChange={(event) => setTimezone(event.target.value)} maxLength={64} required />
                    </label>
                    <button className="w-fit rounded-md bg-primary px-4 py-2 text-primary-foreground" disabled={saving}>{saving ? 'Saving…' : 'Save preferences'}</button>
                </form>
            </section>
            <section className="rounded-lg border bg-card p-6 lg:col-span-2">
                <h2 className="text-lg font-semibold">Privacy and connected apps</h2>
                <p className="mt-2 text-sm text-muted-foreground">Consent, connected applications, passkeys, and account security are managed in Rauthy. Deletion requests are reviewed manually because this platform cannot delete the authoritative Rauthy identity.</p>
                <div className="mt-4 flex flex-wrap gap-3">
                    <a className="rounded-md border px-4 py-2 text-sm" href="/privacy/export">Download platform data</a>
                    <button className="rounded-md border px-4 py-2 text-sm" onClick={() => router.post('/privacy/deletion-request', {})}>Request account deletion</button>
                    <button className="rounded-md border px-4 py-2 text-sm" onClick={() => router.post('/logout')}>Sign out of this portal (keep Rauthy session)</button>
                    <button className="rounded-md border px-4 py-2 text-sm" onClick={() => router.post('/oidc/logout')}>Sign out of DartsBox and Rauthy</button>
                </div>
                <p className="mt-3 text-xs text-muted-foreground">Use the first option for your usual sign-out. Rauthy stays signed in, so you can return without repeating the data-access confirmation. The second option ends the Rauthy session too.</p>
            </section>
        </div>
    );
}
