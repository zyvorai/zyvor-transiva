// Copyright 2026 Zyvor · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import type {ReactNode} from 'react';
import Layout from '@theme/Layout';
import {
  Actions,
  Band,
  Bento,
  Btn,
  CtaBand,
  Grad,
  Headline,
  List,
  StatBar,
  Steps,
  SubNav,
  Terminal,
} from '@site/src/components/zv';

const SUB_LINKS = [
  {to: '#why', label: 'Why'},
  {to: '#capabilities', label: 'Capabilities'},
  {to: '#flow', label: 'How it flows'},
  {to: '#enterprise', label: 'Enterprise'},
  {to: '#open', label: 'Licence'},
];

function Hero() {
  return (
    <Band tone="black" glow center>
      <Headline
        size="display"
        eyebrow="Transiva · workload mobility"
        title={
          <>
            Escape the
            <br />
            renewal <Grad>trap.</Grad>
          </>
        }
        lede="A Go control plane that discovers, inventories and orchestrates workload exports from VMware vSphere and Nutanix AHV, hands the artifacts to h2kvm for conversion, and runs fleet jobs over REST. Zyvor Production Licence v2.0."
      />
      <Actions>
        <Btn to="https://github.com/zyvorai/zyvor-transiva#60-second-quick-start">Get started</Btn>
        <Btn to="#capabilities" variant="ghost">
          See what it does
        </Btn>
      </Actions>
      <Terminal
        title="transivaexport · Nutanix"
        lines={[
          {kind: 'cmd', text: 'transivaexport --provider nutanix -vm web-prod-01 \\'},
          {kind: 'out', text: '  -resolve-containers \\'},
          {kind: 'out', text: '  -mounts default-container:/mnt/nutanix/default'},
          {kind: 'dim', text: '[*] negotiating the Prism v4 API version'},
          {kind: 'dim', text: '[*] reading the disk from the storage container (NFS pickup)'},
          {kind: 'info', text: '[*] converting to qcow2 and writing artifact-manifest.json'},
          {kind: 'ok', text: '[+] export complete, source VM untouched'},
        ]}
      />
      <p className="zv-stat__note" style={{marginTop: '0.9rem'}}>
        Abridged and illustrative; the real run prints live logs and a JSON result.
      </p>
    </Band>
  );
}

function Why() {
  return (
    <Band tone="soft" id="why" center>
      <Headline
        eyebrow="Why Transiva"
        title={
          <>
            Getting out should be <Grad>a job, not a project.</Grad>
          </>
        }
        lede="Every hypervisor renewal buries your VMs deeper in someone else's proprietary API. Getting out usually means a spreadsheet, a maintenance window, and a pile of one-off ovftool invocations that start over when a transfer fails."
      />
      <div className="zv-two" style={{textAlign: 'left'}}>
        <div>
          <h3>What changes</h3>
          <List
            items={[
              'One CLI and job model for both vSphere and Nutanix AHV.',
              'Export jobs through a REST daemon, with retried downloads.',
              'Offline artifacts: the source VM stays untouched until cutover.',
            ]}
          />
        </div>
        <div>
          <h3>The stack around it</h3>
          <p className="zv-note">
            Export with Transiva, convert with h2kvm, assure with GuestKit, operate on Zeus OS.
          </p>
        </div>
      </div>
    </Band>
  );
}

function Capabilities() {
  return (
    <Band tone="light" id="capabilities" center>
      <Headline
        eyebrow="Capabilities"
        title={
          <>
            Two sources. <Grad>One workflow.</Grad>
          </>
        }
      />
      <Bento
        tiles={[
          {title: 'vSphere and Nutanix AHV', body: 'Discover, inventory and export from both through the same CLI and daemon.', to: 'https://github.com/zyvorai/zyvor-transiva', variant: 'dark', more: 'Source on GitHub ›'},
          {title: 'CLI, REST and dashboard', body: 'transivaexport for interactive runs, a daemon with a REST API for fleet jobs, and a web dashboard.', to: 'https://github.com/zyvorai/zyvor-transiva#60-second-quick-start', variant: 'blue', more: 'Quick start ›'},
          {title: 'Offline artifacts', body: 'Exported disks and a manifest, ready for conversion. The source VM stays untouched.', to: '/docs/nutanix', more: 'Nutanix guide ›'},
          {title: 'Hand-off to h2kvm', body: 'h2kvm repairs the guest offline, converts it and lands it on KVM, KubeVirt, Kairon or Machina.', to: 'https://github.com/zyvorai/zyvor-h2kvm', more: 'About h2kvm ›'},
        ]}
      />
    </Band>
  );
}

function Flow() {
  return (
    <Band tone="soft" id="flow" center>
      <Headline
        eyebrow="How it flows"
        title={
          <>
            Four steps. <Grad>No agent in the guest.</Grad>
          </>
        }
      />
      <Steps
        steps={[
          {title: '1 · Discover', body: 'Inventory VMs, disks and storage containers from vSphere or Prism.'},
          {title: '2 · Export', body: 'Download through the vSphere API, or convert NFS-mounted Nutanix disks to qcow2.'},
          {title: '3 · Hand off', body: 'h2kvm repairs and converts the artifact offline.'},
          {title: '4 · Land', body: 'Boot it on KVM or KubeVirt, or hand it to Kairon or Machina.'},
        ]}
      />
    </Band>
  );
}

function Enterprise() {
  const rows: [string, string, string][] = [
    ['Sources', 'vSphere, Nutanix AHV', 'Adds Hyper-V, AWS, Azure, GCP, Proxmox and OpenStack'],
    ['Conversion and guest repair', 'Hand-off to h2kvm', 'Built into the job: boot files and drivers fixed'],
    ['Boot check', '—', 'Optional per job for Linux guests'],
    ['Where it lands', 'Exported artifacts', 'libvirt, KubeVirt or OpenStack'],
    ['Sign-in', 'Local accounts and API keys', 'Adds LDAP, OIDC and SAML'],
    ['AI agents', '—', 'Read-only MCP server'],
    ['Dashboard', 'Export and jobs', 'Redesigned, light and dark: migrate, infrastructure, observe'],
    ['Support', 'GitHub Issues', 'Subscription with response targets, up to 24x7 critical intake'],
  ];
  return (
    <>
      <Band tone="black" glow center id="enterprise">
        <Headline
          eyebrow="Transiva Platform · Enterprise"
          title={
            <>
              All of it.
              <br />
              <Grad>One job.</Grad>
            </>
          }
          lede="This repository proves the export. The enterprise version runs the whole move: more sources, the guest repaired and converted in the same job, and your company sign-in."
        />
        <StatBar
          stats={[
            {value: 8, label: 'source platforms', note: 'This repository has 2.'},
            {value: 1, label: 'job, end to end', note: 'Export, repair, convert, deploy.'},
            {value: 3, label: 'sign-in standards', note: 'LDAP, OIDC and SAML.'},
          ]}
        />
      </Band>
      <Band tone="light" center>
        <Headline
          eyebrow="Compare"
          title={
            <>
              What is <Grad>different.</Grad>
            </>
          }
        />
        <div className="zv-compare">
          <table>
            <thead>
              <tr>
                <th aria-label="Feature" />
                <th scope="col">This repository</th>
                <th scope="col">Enterprise</th>
              </tr>
            </thead>
            <tbody>
              {rows.map(([name, open, ent]) => (
                <tr key={name}>
                  <th scope="row">{name}</th>
                  <td>{open}</td>
                  <td>{ent}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="zv-note">Both editions use the Zyvor Production Licence v2.0: production use needs a paid order.</p>
        <Actions>
          <Btn to="https://zyvor.dev/contact?intent=demo&utm_source=github-pages&utm_medium=transiva">Book a Platform demo</Btn>
          <Btn to="https://zyvor.dev/pricing" variant="ghost">
            See pricing
          </Btn>
        </Actions>
      </Band>
    </>
  );
}

function Open() {
  return (
    <Band tone="soft" id="open" center>
      <Headline
        eyebrow="Source-available"
        title={
          <>
            Zyvor Production Licence v2.0. <Grad>No phone-home.</Grad>
          </>
        }
        lede="No agent in the guest. Source, Dockerfiles and RPM packaging. Two source hypervisors, CLI and REST; a commercial license is required for production use."
      />
      <Actions>
        <Btn to="https://zyvor.dev/pricing">See pricing</Btn>
        <Btn to="https://github.com/zyvorai/zyvor-transiva" variant="ghost">
          View on GitHub
        </Btn>
      </Actions>
    </Band>
  );
}

export default function Home(): ReactNode {
  return (
    <Layout
      title="Transiva — Enterprise Workload Mobility & Migration Control Plane"
      description="Go control plane that discovers, inventories, and orchestrates workload exports from VMware vSphere and Nutanix AHV. Zyvor Production Licence v2.0.">
      <SubNav title="Transiva" links={SUB_LINKS} cta={{to: 'https://github.com/zyvorai/zyvor-transiva#60-second-quick-start', label: 'Get started'}} />
      <main>
        <Hero />
        <Why />
        <Capabilities />
        <Flow />
        <Enterprise />
        <Open />
        <CtaBand title="Start with one VM." lede="Prove the export in your own lab, then plan the wave.">
          <Btn to="https://zyvor.dev/poc?utm_source=github-pages&utm_medium=transiva">Start a 30-day PoC</Btn>
          <Btn to="https://zyvor.dev/contact?intent=demo&utm_source=github-pages&utm_medium=transiva" variant="ghost">
            Book a Platform demo
          </Btn>
        </CtaBand>
      </main>
    </Layout>
  );
}
