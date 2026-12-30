import type { CustomPageProps } from '@halogenhq/core';
import type { OrganizationsProps } from '../organizations.schema';
import { useState, type FormEvent } from 'react';
import { router } from '@inertiajs/react';

/** The `Organizations` page, inside the panel's layout, which shows its title. */
export default function Organizations({ props }: CustomPageProps<OrganizationsProps>) {
    const [name, setName] = useState('');
    const [saving, setSaving] = useState(false);
    function createOrganization(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        router.post('/organizations', { name }, { onFinish: () => setSaving(false) });
    }

    return (
        <div className="grid gap-6">
            <section className="rounded-lg border bg-card p-6">
                <h2 className="text-lg font-semibold">Create an organization</h2>
                <form className="mt-4 flex flex-wrap items-end gap-3" onSubmit={createOrganization}>
                    <label className="grid gap-1 text-sm font-medium">Organization name
                        <input className="min-w-64 rounded-md border bg-background px-3 py-2 font-normal" value={name} onChange={(event) => setName(event.target.value)} minLength={2} maxLength={80} placeholder="Organization name" required />
                    </label>
                    <button className="rounded-md bg-primary px-4 py-2 text-primary-foreground" disabled={saving}>{saving ? 'Creating…' : 'Create'}</button>
                </form>
            </section>
            {props.organizations.map(({ organization, role, applications, members }) => (
                <section className="rounded-lg border bg-card p-6" key={organization.id}>
                    <div className="flex items-start justify-between gap-4">
                        <div><h2 className="text-lg font-semibold">{organization.name}</h2><p className="text-sm text-muted-foreground">{organization.slug} · {role}</p></div>
                        <span className="rounded-full border px-3 py-1 text-xs">{organization.status}</span>
                    </div>
                    <h3 className="mt-5 text-sm font-semibold">Applications</h3>
                    {applications.length === 0 ? <p className="mt-2 text-sm text-muted-foreground">No applications yet.</p> : (
                        <ul className="mt-2 divide-y">{applications.map((app) => <li className="flex items-center justify-between py-3 text-sm" key={app.id}><span>{app.name}</span><span className="text-muted-foreground">{app.status}</span></li>)}</ul>
                    )}
                    <h3 className="mt-5 text-sm font-semibold">Members</h3>
                    <ul className="mt-2 divide-y">{members.map((member) => <li className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm" key={member.user_id}>
                        <span>{member.name}{member.email ? ` · ${member.email}` : ''}</span>
                        <span className="text-muted-foreground">{member.role}</span>
                        {['owner', 'admin'].includes(role) && member.role !== 'owner' && <div className="flex gap-2">
                            <select className="rounded border bg-background px-2 py-1" value={member.role} onChange={(event) => router.post('/memberships/update', { organization_id: organization.id, user_id: member.user_id, role: event.target.value })} aria-label={`Change ${member.name}'s role`}>
                                <option value="admin">Admin</option><option value="developer">Developer</option><option value="viewer">Viewer</option>
                            </select>
                            {role === 'owner' && <button className="underline" onClick={() => router.post('/organizations/transfer-ownership', { organization_id: organization.id, user_id: member.user_id })}>Transfer ownership</button>}
                            <button className="underline" onClick={() => router.post('/memberships/remove', { organization_id: organization.id, user_id: member.user_id })}>Remove</button>
                        </div>}
                    </li>)}</ul>
                    {['owner', 'admin', 'developer'].includes(role) && <ApplicationForm organizationId={organization.id} applications={applications} />}
                    <p className="mt-4 text-xs text-muted-foreground">Application drafts and scope requests are reviewed manually. Rauthy client provisioning remains disabled.</p>
                </section>
            ))}
            {props.organizations.length === 0 && <p className="text-sm text-muted-foreground">Create an organization to start an application registration.</p>}
        </div>
    );
}

function ApplicationForm({ organizationId, applications }: { organizationId: number; applications: OrganizationsProps['organizations'][number]['applications'] }) {
    const [open, setOpen] = useState(false);
    const [saving, setSaving] = useState(false);
    const [name, setName] = useState('');
    const [description, setDescription] = useState('');
    const [websiteUrl, setWebsiteUrl] = useState('https://');
    const [privacyUrl, setPrivacyUrl] = useState('https://');
    const [contactEmail, setContactEmail] = useState('');
    const [redirectURI, setRedirectURI] = useState('https://');
    const [scopes, setScopes] = useState('dartsbox.identity.read');
    function create(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        router.post('/applications', {
            organization_id: organizationId, name, description, website_url: websiteUrl,
            privacy_url: privacyUrl, contact_email: contactEmail, client_type: 'web',
            redirect_uris: [redirectURI], scopes: scopes.split(/[ ,]+/).filter(Boolean),
        }, { onFinish: () => setSaving(false) });
    }
    return <div className="mt-5 border-t pt-4">
        <button className="text-sm font-medium underline" onClick={() => setOpen(!open)}>{open ? 'Close application form' : 'Create application draft'}</button>
        {open && <form className="mt-4 grid gap-3 md:grid-cols-2" onSubmit={create}>
            <label className="grid gap-1 text-sm font-medium" htmlFor={`application-name-${organizationId}`}>Application name
                <input id={`application-name-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" value={name} onChange={(event) => setName(event.target.value)} placeholder="Application name" required maxLength={100} />
            </label>
            <label className="grid gap-1 text-sm font-medium" htmlFor={`contact-email-${organizationId}`}>Contact email
                <input id={`contact-email-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" type="email" value={contactEmail} onChange={(event) => setContactEmail(event.target.value)} placeholder="Contact email" required />
            </label>
            <label className="grid gap-1 text-sm font-medium" htmlFor={`website-url-${organizationId}`}>Website URL
                <input id={`website-url-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" type="url" value={websiteUrl} onChange={(event) => setWebsiteUrl(event.target.value)} placeholder="https://" required />
            </label>
            <label className="grid gap-1 text-sm font-medium" htmlFor={`privacy-url-${organizationId}`}>Privacy policy URL
                <input id={`privacy-url-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" type="url" value={privacyUrl} onChange={(event) => setPrivacyUrl(event.target.value)} placeholder="https://" required />
            </label>
            <label className="grid gap-1 text-sm font-medium md:col-span-2" htmlFor={`redirect-uri-${organizationId}`}>Redirect URI
                <input id={`redirect-uri-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" type="url" value={redirectURI} onChange={(event) => setRedirectURI(event.target.value)} placeholder="Exact HTTPS redirect URI" required />
            </label>
            <label className="grid gap-1 text-sm font-medium md:col-span-2" htmlFor={`application-description-${organizationId}`}>Application description
                <textarea id={`application-description-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" value={description} onChange={(event) => setDescription(event.target.value)} placeholder="What does the application do?" required maxLength={2000} />
            </label>
            <label className="grid gap-1 text-sm font-medium md:col-span-2" htmlFor={`requested-scopes-${organizationId}`}>Requested scopes
                <input id={`requested-scopes-${organizationId}`} className="rounded-md border bg-background px-3 py-2 font-normal" value={scopes} onChange={(event) => setScopes(event.target.value)} placeholder="Separate scopes with spaces" />
            </label>
            <button className="w-fit rounded-md bg-primary px-4 py-2 text-primary-foreground" disabled={saving}>{saving ? 'Saving…' : 'Save draft'}</button>
        </form>}
        {applications.filter((app) => app.status === 'draft').map((app) => <button className="ml-3 mt-4 text-sm underline" key={app.id} onClick={() => router.post('/applications/submit', { application_id: app.id })}>Submit {app.name} for review</button>)}
    </div>;
}
