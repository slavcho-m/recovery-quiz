# Infrastructure and first deploy

Everything runs in `eu-central-1` (CloudFront's certificate is the one exception, `us-east-1`).

Files:

- `template.yaml`: the application stack (`recovery-quiz`): site, API, table, key, the FHIR exporter (stream, Lambda, encrypted export bucket, dead-letter queue), alarms.
- `bootstrap.yaml`: deployed once by you: the trust link to GitHub, the package bucket, the two deploy roles.
- `placeholder/index.html`: the "coming soon" page uploaded until the real site exists.

After the first deploy, every push to `main` that passes the checks deploys itself (`.github/workflows/ci-cd.yml`).

You need: AWS CLI v2 and SAM CLI, logged in as an administrator for steps 1-5, Go, and the GitHub CLI (`gh`).

## First deploy

1. Set the default region.

   ```sh
   aws configure set region eu-central-1
   ```

2. Deploy the bootstrap stack, then print its outputs. An account can have only one GitHub OIDC provider: if this fails with "provider already exists", delete the `GitHubOidcProvider` resource from `bootstrap.yaml` and reference the existing provider's ARN in `GitHubDeployRole` instead.

   ```sh
   aws cloudformation deploy \
     --template-file infra/bootstrap.yaml \
     --stack-name recovery-quiz-bootstrap \
     --capabilities CAPABILITY_NAMED_IAM

   aws cloudformation describe-stacks --stack-name recovery-quiz-bootstrap \
     --query "Stacks[0].Outputs" --output table
   ```

3. Request the certificate in us-east-1 (CloudFront only reads certificates from there), print the DNS validation record, and add it in Cloudflare as **DNS only (grey cloud)**: a proxied record cannot validate.

   ```sh
   CERT_ARN=$(aws acm request-certificate --region us-east-1 \
     --domain-name quiz.mickovski.com --validation-method DNS \
     --query CertificateArn --output text)
   echo "$CERT_ARN"

   aws acm describe-certificate --region us-east-1 --certificate-arn "$CERT_ARN" \
     --query "Certificate.DomainValidationOptions[0].ResourceRecord" --output table

   # Repeat until it prints ISSUED (a few minutes after the CNAME is in place).
   aws acm describe-certificate --region us-east-1 --certificate-arn "$CERT_ARN" \
     --query "Certificate.Status" --output text
   ```

4. Set the GitHub repository variables (public repo: nothing private is committed). Run `gh auth login` first if needed.

   ```sh
   OUT() { aws cloudformation describe-stacks --stack-name recovery-quiz-bootstrap \
     --query "Stacks[0].Outputs[?OutputKey=='$1'].OutputValue" --output text; }

   gh variable set AWS_DEPLOY_ROLE_ARN    --repo slavcho-m/recovery-quiz --body "$(OUT DeployRoleArn)"
   gh variable set CFN_EXECUTION_ROLE_ARN --repo slavcho-m/recovery-quiz --body "$(OUT CfnExecutionRoleArn)"
   gh variable set ARTIFACTS_BUCKET       --repo slavcho-m/recovery-quiz --body "$(OUT ArtifactsBucketName)"
   gh variable set ALARM_EMAIL            --repo slavcho-m/recovery-quiz --body "you@example.com"
   gh variable set CERTIFICATE_ARN        --repo slavcho-m/recovery-quiz --body "$CERT_ARN"
   ```

   The workflow's `deploy` job uses the `production` environment: create it in GitHub (Settings, Environments) if it does not exist. Repository variables are visible to it. Add required reviewers there if you want a manual approval before each deploy.

5. First deploy from your PC, with the same flags CI uses (your own credentials, CloudFormation builds through the execution role). Run from the repository root.

   ```sh
   sam build -t infra/template.yaml

   sam deploy \
     --role-arn "$(OUT CfnExecutionRoleArn)" \
     --s3-bucket "$(OUT ArtifactsBucketName)" \
     --s3-prefix recovery-quiz \
     --parameter-overrides "AlarmEmail=you@example.com" "CertificateArn=$CERT_ARN" \
     --no-fail-on-empty-changeset
   ```

   CloudFront takes 5-10 minutes to create. Then read the stack outputs:

   ```sh
   OUTS() { aws cloudformation describe-stacks --stack-name recovery-quiz \
     --query "Stacks[0].Outputs[?OutputKey=='$1'].OutputValue" --output text; }
   OUTS DistributionDomainName
   ```

6. Upload the placeholder page and clear the cache, then point the host name at the distribution: in Cloudflare add a CNAME `quiz` -> the distribution domain (`dxxxx.cloudfront.net`), **DNS only (grey cloud)**. A proxied record would put Cloudflare in front of CloudFront and break the certificate and the cache rules.

   ```sh
   BUCKET=$(OUTS WebBucketName)
   aws s3 cp infra/placeholder/index.html "s3://$BUCKET/index.html" --cache-control "no-cache"
   aws cloudfront create-invalidation --distribution-id "$(OUTS DistributionId)" --paths "/*"
   ```

7. Confirm the subscription email from AWS SNS (the alarms stay silent until you do), then run the smoke test against the real host name (it walks a whole quiz through CloudFront, API Gateway, Lambda and DynamoDB).

   ```sh
   cd backend && go run ./cmd/smoke -base https://quiz.mickovski.com
   ```

   If the DNS record is not live yet, run it against `https://$(OUTS DistributionDomainName)` instead.

From here on, push to `main` and the pipeline does steps 5-7 for you.

## Updating the bootstrap stack

When `bootstrap.yaml` changes (for example new permissions for new resources), an administrator re-deploys it by hand BEFORE the change that needs it merges: the pipeline's role cannot edit its own permissions. Re-run the deploy **with** the repository parameter, because CloudFormation keeps the previous parameter values on an existing stack, so a default changed in the file does not apply:

```sh
aws cloudformation deploy \
  --template-file infra/bootstrap.yaml \
  --stack-name recovery-quiz-bootstrap \
  --capabilities CAPABILITY_NAMED_IAM \
  --parameter-overrides "GitHubRepository=slavcho-m@134898145/recovery-quiz@1501481081"
```

## Notes

- Cost: everything is pay-per-use; an idle stack costs about the KMS key ($1/month) and nothing else worth mentioning.
- The FHIR exporter writes one QuestionnaireResponse per completed session to the export bucket (`ExportBucketName` output), encrypted with the key, expiring after 30 days. The pipeline cannot read it on purpose (so there is no export check in the smoke test); read it with an admin role. A record that fails every retry lands in the dead-letter queue and rings the alarm email.
- The API's own `execute-api` URL also works directly (output `ApiEndpoint`). The public path is the CloudFront one; the throttling applies to both.
- Without `CertificateArn` the stack works on the `*.cloudfront.net` domain only (CloudFront then cannot enforce TLS 1.2 as the minimum; it can once a certificate is attached).

## Teardown

1. The table has `DeletionProtectionEnabled` and a `Retain` policy, the key, the site bucket and the FHIR export bucket are also retained. Deleting the stack removes the rest and leaves these behind on purpose.
2. To remove everything for real: disable table deletion protection first (`aws dynamodb update-table --table-name <name> --no-deletion-protection-enabled`), delete the stack (`aws cloudformation delete-stack --stack-name recovery-quiz`), then delete the retained table, empty and delete the retained site bucket (it is versioned: delete all versions), and schedule the key for deletion (`aws kms schedule-key-deletion`, 7-30 day wait).
3. Delete `recovery-quiz-bootstrap` last (empty the artifacts bucket first). Remove the `quiz` CNAME and the ACM validation record in Cloudflare.
