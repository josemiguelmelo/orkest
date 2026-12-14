import { useId, useState } from 'react';
import { Boxes, Cpu, Hammer, Layers3, PackageCheck } from 'lucide-react';
import { useQuery } from '@tanstack/react-query';
import { useApp } from '../../app/context';
import * as sdk from '../../shared/api/generated/sdk.gen';
import type { ExecutionProfile } from '../../shared/api/generated/types.gen';
import { command, data } from '../../shared/api/client';
import { path, profilesQuery, useRefresh } from '../../shared/api/queries';
import { Button } from '../../shared/ui/button';
import { Dialog } from '../../shared/ui/dialog';
import { PageHeader, Loading, ErrorState, Badge, CreateButton } from '../../shared/ui/common';
import { Field } from '../../shared/ui/form';
import { useAction } from '../../shared/use-action';

function imageStatus(status: string, prebuilt: boolean) {
  return prebuilt && ['building', 'reconciling'].includes(status) ? 'validating' : status;
}

export function ProfilesPage() {
  const { scope, permissions } = useApp();
  const profiles = useQuery(profilesQuery(scope));
  const [editing, setEditing] = useState<ExecutionProfile | null | undefined>();
  const [history, setHistory] = useState<ExecutionProfile>();
  return (
    <>
      <PageHeader
        title="Execution profiles"
        description="Configure runtime images for your agents. Updated images apply after active work finishes."
      >
        {permissions.workspaceAdmin && (
          <CreateButton onClick={() => setEditing(null)}>New profile</CreateButton>
        )}
      </PageHeader>
      {profiles.isPending ? (
        <Loading />
      ) : profiles.isError ? (
        <ErrorState error={profiles.error} />
      ) : !profiles.data.length ? (
        <div className="repository-empty">
          <div className="repository-empty-icon">
            <Boxes size={24} />
          </div>
          <h2>No execution profiles</h2>
          <p className="muted">
            Create a profile with the execution image and agent runtime your workspace needs.
          </p>
          {permissions.workspaceAdmin && (
            <CreateButton onClick={() => setEditing(null)}>Create your first profile</CreateButton>
          )}
        </div>
      ) : (
        <>
          <div className="repository-list-heading">
            <span>
              {profiles.data.length}{' '}
              {profiles.data.length === 1 ? 'execution profile' : 'execution profiles'}
            </span>
            <span className="muted">Runtime images available to workspace agents</span>
          </div>
          <div className="grid">
            {profiles.data.map((p) => (
              <article className="profile-card" key={p.id}>
                <div className="profile-card-heading">
                  <div className="repository-card-icon">
                    <Boxes size={19} />
                  </div>
                  <div className="profile-card-title">
                    <h3>{p.name}</h3>
                    <p>{p.description || 'No description provided'}</p>
                  </div>
                  <Badge>
                    <span className={`profile-status-dot profile-status-${p.status}`} />
                    {imageStatus(p.status, p.imageSource === 'prebuilt')}
                  </Badge>
                </div>
                <div className="profile-runtime">
                  <Cpu size={14} />
                  <span>
                    {p.imageSource === 'prebuilt' ? 'Detected runtimes' : 'Agent runtime'}
                  </span>
                  <code>
                    {p.imageSource === 'prebuilt'
                      ? p.executionRuntimes?.join(', ') || 'Pending'
                      : p.runtime}
                  </code>
                </div>
                <div className="profile-image">
                  <Layers3 size={14} />
                  <code title={p.prebuiltImage ?? p.toolchainImage}>
                    {p.prebuiltImage ?? p.toolchainImage}
                  </code>
                </div>
                {p.buildError && (
                  <div className="notice error" role="alert">
                    <strong>
                      {p.imageSource === 'prebuilt'
                        ? 'Image validation unsuccessful'
                        : 'Build unsuccessful'}
                    </strong>
                    <p>{p.buildError}</p>
                  </div>
                )}
                {p.executionImage && (
                  <p className="profile-prepared muted">
                    A prepared image is available
                    {p.status !== 'ready' ? ' while changes are being prepared' : ''}.
                  </p>
                )}
                <div className="profile-card-actions">
                  {permissions.workspaceAdmin && (
                    <Button variant="outline" size="sm" onClick={() => setEditing(p)}>
                      Edit profile
                    </Button>
                  )}
                  <Button variant="outline" size="sm" onClick={() => setHistory(p)}>
                    Image history
                  </Button>
                </div>
              </article>
            ))}
          </div>
        </>
      )}
      {editing !== undefined && (
        <ProfileEditor
          key={editing?.id ?? 'new'}
          profile={editing}
          close={() => setEditing(undefined)}
        />
      )}
      {history && <BuildHistory profile={history} close={() => setHistory(undefined)} />}
    </>
  );
}

const profileImageSources = [
  {
    value: 'prebuilt',
    label: 'Prebuilt image',
    description: 'Validate a published execution image and detect its runtimes.',
    icon: PackageCheck,
  },
  {
    value: 'toolchain',
    label: 'Build from toolchain',
    description: 'Add a runtime to your toolchain image and publish the result.',
    icon: Hammer,
  },
] as const;

function ProfileEditor({
  profile,
  close,
}: {
  profile: ExecutionProfile | null;
  close: () => void;
}) {
  const { scope } = useApp();
  const refresh = useRefresh();
  const action = useAction();
  const [name, setName] = useState(profile?.name ?? '');
  const [description, setDescription] = useState(profile?.description ?? '');
  const [runtime, setRuntime] = useState<
    'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro'
  >(profile?.runtime ?? 'opencode');
  const [imageSource, setImageSource] = useState<'prebuilt' | 'toolchain'>(
    profile?.imageSource ?? (profile?.toolchainImage ? 'toolchain' : 'prebuilt'),
  );
  const [toolchainImage, setToolchainImage] = useState(profile?.toolchainImage ?? '');
  const [prebuiltImage, setPrebuiltImage] = useState(profile?.prebuiltImage ?? '');
  const prebuilt = imageSource === 'prebuilt';
  const sourceId = useId();
  return (
    <Dialog
      open
      className="execution-profile-dialog"
      title={profile ? 'Edit execution profile' : 'Create execution profile'}
      onOpenChange={(v) => {
        if (!v && !action.pending) close();
      }}
    >
      <form
        className="form-stack profile-form"
        onSubmit={(e) => {
          e.preventDefault();
          void action.run(async () => {
            const body = {
              name,
              description,
              imageSource,
              ...(prebuilt ? { prebuiltImage } : { runtime, toolchainImage }),
              generation: profile?.generation ?? 0,
            };
            if (profile)
              await data(
                sdk.updateExecutionProfile({
                  ...command,
                  path: { ...path(scope), profileID: profile.id },
                  body,
                }),
              );
            else await data(sdk.createExecutionProfile({ ...command, path: path(scope), body }));
            await refresh(scope);
            close();
          });
        }}
      >
        <div className="profile-form-fields">
          <Field label="Name">
            <input
              required
              maxLength={200}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Backend development"
              readOnly={action.pending}
              autoFocus
            />
          </Field>
          <Field label="Description (optional)">
            <textarea
              maxLength={2000}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="What tools or projects does this profile support?"
              readOnly={action.pending}
              rows={2}
            />
          </Field>
          <fieldset className="profile-source-picker" disabled={action.pending}>
            <legend>Image source</legend>
            <div className="profile-source-options">
              {profileImageSources.map(({ value, label, description, icon: Icon }) => (
                <label key={value} className="profile-source-option">
                  <input
                    type="radio"
                    name={sourceId}
                    value={value}
                    checked={imageSource === value}
                    onChange={() => setImageSource(value)}
                    aria-labelledby={`${sourceId}-${value}-label`}
                    aria-describedby={`${sourceId}-${value}-description`}
                  />
                  <Icon size={17} aria-hidden="true" />
                  <span id={`${sourceId}-${value}-label`} className="profile-source-name">
                    {label}
                  </span>
                  <span
                    id={`${sourceId}-${value}-description`}
                    className="profile-source-description"
                  >
                    {description}
                  </span>
                </label>
              ))}
            </div>
          </fieldset>
          <div className="profile-image-fields">
            {prebuilt ? (
              <>
                <Field
                  label="Prebuilt execution image"
                  hint="Enter a published registry reference with a tag or digest. The image must include agentctl."
                >
                  <input
                    className="profile-image-input"
                    required
                    value={prebuiltImage}
                    onChange={(e) => setPrebuiltImage(e.target.value)}
                    placeholder="registry.example.com/team/execution:1.0"
                    spellCheck={false}
                    autoCapitalize="none"
                    readOnly={action.pending}
                  />
                </Field>
                {profile?.imageSource === 'prebuilt' && !!profile.executionRuntimes?.length && (
                  <div className="profile-detected-runtimes">
                    <Cpu size={15} aria-hidden="true" />
                    <span>Runtimes on the current ready image</span>
                    <ul>
                      {profile.executionRuntimes.map((name) => (
                        <li key={name}>{name}</li>
                      ))}
                    </ul>
                  </div>
                )}
              </>
            ) : (
              <>
                <Field
                  label="Toolchain image"
                  hint="Enter a published image based on a supported Orkest foundation."
                >
                  <input
                    className="profile-image-input"
                    required
                    value={toolchainImage}
                    onChange={(e) => setToolchainImage(e.target.value)}
                    placeholder="registry.example.com/team/java-tools:21"
                    spellCheck={false}
                    autoCapitalize="none"
                    readOnly={action.pending}
                  />
                </Field>
                <Field
                  label="Agent runtime"
                  hint={
                    profile?.imageSource === 'toolchain'
                      ? 'Create a new toolchain profile to change the runtime.'
                      : ''
                  }
                >
                  <select
                    disabled={action.pending || profile?.imageSource === 'toolchain'}
                    value={runtime}
                    onChange={(e) => setRuntime(e.target.value as typeof runtime)}
                  >
                    <option value="opencode">OpenCode</option>
                    <option value="claude-code">Claude Code</option>
                    <option value="codex">Codex</option>
                    <option value="github-copilot">GitHub Copilot</option>
                    <option value="kiro">Kiro</option>
                  </select>
                </Field>
              </>
            )}
          </div>
        </div>
        {!!action.error && <ErrorState error={action.error} />}
        <div className="form-actions">
          <Button type="button" variant="outline" disabled={action.pending} onClick={close}>
            Cancel
          </Button>
          <Button type="submit" disabled={action.pending}>
            {action.pending
              ? 'Saving…'
              : `${profile ? 'Save' : 'Create'} and ${prebuilt ? 'validate' : 'build'}`}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}

function BuildHistory({ profile, close }: { profile: ExecutionProfile; close: () => void }) {
  const { scope } = useApp();
  const builds = useQuery({
    queryKey: [...profilesQuery(scope).queryKey, profile.id, 'builds'],
    queryFn: ({ signal }) =>
      data(
        sdk.listExecutionProfileBuilds({
          ...command,
          path: { ...path(scope), profileID: profile.id },
          signal,
        }),
      ),
    refetchInterval: (q) =>
      q.state.data?.some((b) => ['queued', 'building', 'reconciling'].includes(b.status))
        ? 2000
        : false,
  });
  return (
    <Dialog
      open
      title={`${profile.name} image history`}
      onOpenChange={(v) => {
        if (!v) close();
      }}
    >
      {builds.isPending ? (
        <Loading />
      ) : builds.isError ? (
        <ErrorState error={builds.error} />
      ) : (
        <ul>
          {builds.data.map((b) => (
            <li key={b.id}>
              <Badge>{imageStatus(b.status, b.imageSource === 'prebuilt')}</Badge>{' '}
              {new Date(b.createdAt).toLocaleString()}
              <p>{b.buildError || b.executionImage || b.prebuiltImage || b.toolchainImage}</p>
              {!!b.executionRuntimes?.length && <p>{b.executionRuntimes.join(', ')}</p>}
            </li>
          ))}
        </ul>
      )}
    </Dialog>
  );
}
