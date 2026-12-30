import type { CustomPageProps } from '@halogenhq/core';
import { useState, type FormEvent } from 'react';
import { router } from '@inertiajs/react';

type Scope = { id: number; scope: string; status: string };
type Review = {
    application: { id: number; name: string; description: string; website_url: string; privacy_url: string; contact_email: string };
    organization: { name: string; slug: string };
    redirect_uris: { uri: string }[];
    scopes: Scope[];
};
type Props = { reviews: Review[] };

export default function ApplicationReviews({ props }: CustomPageProps<Props>) {
    return <div className="grid gap-5">
        <p className="text-sm text-muted-foreground">Approving activates the application in DartsBox. Create its Rauthy client first, then enter the exact client ID here.</p>
        {props.reviews.length === 0 && <p className="rounded-lg border bg-card p-6 text-sm text-muted-foreground">No applications are waiting for review.</p>}
        {props.reviews.map((review) => <ReviewCard key={review.application.id} review={review} />)}
    </div>;
}

function ReviewCard({ review }: { review: Review }) {
    const [clientID, setClientID] = useState('');
    const [scopes, setScopes] = useState(review.scopes.map((scope) => scope.scope));
    const [saving, setSaving] = useState(false);
    const app = review.application;
    function approve(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        router.post('/applications/review/approve', { application_id: app.id, rauthy_client_id: clientID, approved_scopes: scopes }, { onFinish: () => setSaving(false) });
    }
    return <section className="grid gap-4 rounded-lg border bg-card p-6">
        <header><h2 className="text-lg font-semibold">{app.name}</h2><p className="text-sm text-muted-foreground">{review.organization.name} · {review.organization.slug}</p></header>
        <p className="whitespace-pre-wrap text-sm">{app.description}</p>
        <dl className="grid gap-2 text-sm sm:grid-cols-2">
            <div><dt className="font-medium">Website</dt><dd><a className="underline" href={app.website_url} target="_blank" rel="noreferrer">{app.website_url}</a></dd></div>
            <div><dt className="font-medium">Privacy policy</dt><dd><a className="underline" href={app.privacy_url} target="_blank" rel="noreferrer">{app.privacy_url}</a></dd></div>
            <div><dt className="font-medium">Contact</dt><dd><a className="underline" href={`mailto:${app.contact_email}`}>{app.contact_email}</a></dd></div>
            <div><dt className="font-medium">Redirect URIs</dt><dd>{review.redirect_uris.map((item) => <div key={item.uri}>{item.uri}</div>)}</dd></div>
        </dl>
        <form className="grid gap-4 border-t pt-4" onSubmit={approve}>
            <fieldset className="grid gap-2"><legend className="text-sm font-semibold">Approve scopes</legend>
                {review.scopes.map((scope) => <label className="flex items-center gap-2 text-sm" key={scope.id}>
                    <input type="checkbox" checked={scopes.includes(scope.scope)} onChange={(event) => setScopes(event.target.checked ? [...scopes, scope.scope] : scopes.filter((value) => value !== scope.scope))} />{scope.scope}
                </label>)}
            </fieldset>
            <label className="grid gap-1 text-sm font-medium">Rauthy client ID
                <input className="rounded-md border bg-background px-3 py-2 font-normal" value={clientID} onChange={(event) => setClientID(event.target.value)} required maxLength={255} placeholder="Exact client ID created in Rauthy" />
            </label>
            <div className="flex flex-wrap gap-3">
                <button className="rounded-md bg-primary px-4 py-2 text-primary-foreground" disabled={saving || scopes.length === 0}>{saving ? 'Saving…' : 'Approve and activate'}</button>
                <button className="rounded-md border px-4 py-2" type="button" disabled={saving} onClick={() => { if (window.confirm(`Reject ${app.name}?`)) router.post('/applications/review/reject', { application_id: app.id }); }}>Reject application</button>
            </div>
        </form>
    </section>;
}
