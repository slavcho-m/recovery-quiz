# Infrastructure

Everything runs in `eu-central-1` (CloudFront's certificate is the one exception, `us-east-1`).

Files:

- `template.yaml`: the application stack (`recovery-quiz`): site, API, table, key, the FHIR exporter (stream, Lambda, encrypted export bucket, dead-letter queue), alarms.
- `bootstrap.yaml`: deployed once by you: the trust link to GitHub, the package bucket, the two deploy roles.

After the first deploy, every push to `main` that passes the checks deploys itself (`.github/workflows/ci-cd.yml`).

## Notes

- Cost: everything is pay-per-use; an idle stack costs about the KMS key ($1/month) and nothing else worth mentioning.
- The FHIR exporter writes one QuestionnaireResponse per completed session to the export bucket (`ExportBucketName` output), encrypted with the key, expiring after 30 days. The pipeline cannot read it on purpose (so there is no export check in the smoke test); read it with an admin role. A record that fails every retry lands in the dead-letter queue and rings the alarm email.
- The API's own `execute-api` URL also works directly (output `ApiEndpoint`). The public path is the CloudFront one; the throttling applies to both.
- Without `CertificateArn` the stack works on the `*.cloudfront.net` domain only (CloudFront then cannot enforce TLS 1.2 as the minimum; it can once a certificate is attached).

## Teardown

1. The table has `DeletionProtectionEnabled` and a `Retain` policy, the key, the site bucket and the FHIR export bucket are also retained. Deleting the stack removes the rest and leaves these behind on purpose.
2. To remove everything for real: disable table deletion protection first (`aws dynamodb update-table --table-name <name> --no-deletion-protection-enabled`), delete the stack (`aws cloudformation delete-stack --stack-name recovery-quiz`), then delete the retained table, empty and delete the retained site bucket (it is versioned: delete all versions), and schedule the key for deletion (`aws kms schedule-key-deletion`, 7-30 day wait).
3. Delete `recovery-quiz-bootstrap` last (empty the artifacts bucket first).
