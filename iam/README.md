# IAM Roles for Service Accounts (IRSA)

See:

- https://www.notion.so/autopilothq/IAM-Role-for-Service-Accounts-974b0bedca4d4603ba8d2ba3a1d3276d
- https://aws.amazon.com/blogs/opensource/introducing-fine-grained-iam-roles-service-accounts/
- https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html

In this folder, create files that match the name of your process, e.g. main = main.yaml

```yaml
---

- name: s3-file-bucket
  description: Perform S3 actions within the file bucket
  statements: |
    {
      "Version":"2012-10-17",
      "Statement":[
        {
          "Sid":"",
          "Effect":"Allow",
          "Action":[
            "s3:PutObjectAcl",
            "s3:PutObject",
            "s3:ListBucket",
            "s3:GetObjectAcl",
            "s3:GetObject",
            "s3:GetBucketAcl",
            "s3:DeleteObject"
          ],
          "Resource":[
            "arn:aws:s3:::ap3-*-files",
            "arn:aws:s3:::ap3-*-files/*"
          ]
        }
      ]
    }

```
