import common from '../rundown.module.css';
import styles from './SecuritySection.module.css';
import { Legend, Section } from '../shared';

interface Layer {
  name: string;
  now: string[];
  phi: string[];
}

const LAYERS: Layer[] = [
  {
    name: 'Edge',
    now: ['CloudFront: HTTP redirects to HTTPS, TLS 1.2 or newer', "Content security policy: the site's own origin only", 'HSTS for 2 years, nosniff, no framing', 'No third-party scripts, fonts or analytics', 'Cloudflare is DNS only: nothing sits in front of the page'],
    phi: ['A WAF in front of CloudFront (one attachment point, which is what the single domain is for)', 'PrivateLink endpoints (needs the functions in a VPC)'],
  },
  {
    name: 'API',
    now: ['Throttling: 50 requests per second, burst 100', 'Strict validation: JSON only, 8 KiB cap, no unknown fields', 'Logs hold no bodies, answers, paths or IPs, only a hash of the session ID (tested)', 'One least-privilege execution role per function'],
    phi: ['CloudWatch Logs data protection (masking) as a second line', 'CloudTrail with data events on, reviewed regularly'],
  },
  {
    name: 'Data',
    now: ['Customer-managed KMS key for the table and the export bucket', 'Point-in-time recovery (35 days)', 'TTL: sessions expire 30 days after the last write, checked by the service too', 'Export bucket: private, TLS-only, versioned, 30-day expiry'],
    phi: ['An AWS BAA, accepted in AWS Artifact', 'AWS Backup and a tested restore', 'A retention period from legal and clinical requirements, and a shorter or no PITR if the deletion promise is strict'],
  },
  {
    name: 'Identity',
    now: ['Keyless deploys: GitHub OIDC, no AWS keys in GitHub', 'Execution-role split: the deploy role can only start one stack; CloudFormation holds the permissions', 'Trust is the production environment (main only), not a branch, and names owner and repository by immutable numeric ID', 'The session ID (128 random bits) is the only credential, and it never appears in logs or S3 keys'],
    phi: ['Accounts (Amazon Cognito) so each person has a unique identity', 'A risk analysis, workforce training and policies: organisational duties no AWS feature replaces'],
  },
];

export function SecuritySection() {
  return (
    <Section id="security" number={7} title="Security and HIPAA" summary="Four layers, each split into what is in the repository today and what real patient data would add. This demo holds no identifiers and only synthetic answers, so HIPAA does not apply to it.">
      <Legend
        items={[
          { swatch: 'sw_now', text: 'Implemented now: in this repository' },
          { swatch: 'sw_designed', text: 'For real PHI: would be added' },
        ]}
      />
      <ol className={styles.layers}>
        {LAYERS.map((l) => (
          <li key={l.name} className={styles.layer}>
            <h3 className={styles.layerName}>{l.name}</h3>
            <div className={common.layerBody}>
              <div className={common.layerNow}>
                <h4 className={common.h4}>Implemented now</h4>
                <ul className={common.plainList}>{l.now.map((x) => <li key={x}>{x}</li>)}</ul>
              </div>
              <div className={common.layerPhi}>
                <h4 className={common.h4}>For real PHI</h4>
                <ul className={common.plainList}>{l.phi.map((x) => <li key={x}>{x}</li>)}</ul>
              </div>
            </div>
          </li>
        ))}
      </ol>
      <p className={common.muted}>No BAA is signed on this account, and none should be on an account that holds no real PHI. This is not legal advice.</p>
    </Section>
  );
}
