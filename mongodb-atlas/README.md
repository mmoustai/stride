# MongoDB Atlas Permissions
See Also:

- https://github.com/autopilot3/ap3-kubernetes-deployer-go/tree/master/services/atlas

In this folder, create files that match the name of your process, e.g. main = main.yaml.tpl

## Checklist for using MongoDB Atlas with IAM Roles

- [ ] Created Template file in the `mongodb-atlas` folder
- [ ] Updated your code to use the ap3-helpers-go `CreateMongoClient` helper
- [ ] Updated your environment config (When ready to move to Passwordless Authentication)
  - [ ] Update your MongoDbUrl config to remove the username+password
  - [ ] Set `AP3_MONGO_IAM` to `true` (or any non-empty value)

## Template Configuration
A file matching the project is necessary in the `mongodb-atlas` directory of the project being deployed.

Any time this file is present, the deployer will ensure that the role and permissions are created.

If your template is incorrect, your deployment will fail.

Example, `mongodb-atlas/main.yaml.tpl`:

```yaml
---
project: ap3-{{ .Env }} # Required. Must be the MongoDB Atlas project name.
roles: # Required. Set to [] if you don't want any permissions granted.
  - database: foo # Required. The name of the database to grant
    collection: bar # Optional. The name of the collections to grant
    role: read # The MongoDb Role to grant
  - database: campaigns
    role: readWrite
  - database: contacts
    role: read

```

Reference for the MongoDB Database User Roles: https://docs.mongodb.com/manual/reference/built-in-roles/#database-user-roles

The use of any of the 'All-Database' roles, such as `readWriteAnyDatabase` is discouraged.

## Code Configuration
To use the IAM based authentication, applications should use the [ap3-helpers-go/mongo CreateMongoClient](https://github.com/autopilot3/ap3-helpers-go/blob/master/mongo/client.go) method to set up the MongoDB Client.

This can be done ahead of role creation and environmental changes.

This checks for an environment variable `AP3_MONGO_IAM` being set to a non-empty value before trying to connect using IAM.

### Example old code

```go
mongoClient, err := mongo.Connect(mongoCtx, options.Client().ApplyURI(conf.SomeServiceMongoURL))
if err != nil {
  panic(fmt.Errorf("Couldn't connect to Mongo: %w", err))
}
```

### Example new code

```go
// in import:
import (
  mongohelper "github.com/autopilot3/ap3-helpers-go/mongo"
)

// in your function:
mongoClient, err := mongohelper.CreateMongoClient(mongoCtx, conf.SomeServiceMongoURL)
if err != nil {
  panic(fmt.Errorf("Couldn't connect to Mongo: %w", err))
}
```

## Environmental configuration
When you are ready to move the application over to using Passwordless Authentication, you will need to update the application's environment configuration using `edit-env.sh`.

Ensure you have removed the username and password from your Mongo URL and set AP3_MONGO_IAM to true.

### Example Old Application Config

```
AP3_CAMPAIGNS_MONGO_URL: "mongodb+srv://someusername:somepassword@server.example.com/db?retryWrites=true"
```

### Example New Application Config

```
AP3_CAMPAIGNS_MONGO_URL: "mongodb+srv://ap3-stg-mongo-01-pl-0.2tnp8.mongodb.net/ap3campaigns?retryWrites=true"
AP3_MONGO_IAM: true
```

## How do I know if it's deployed?

During deployment, the ap3-kubernetes-deployer-go will emit log entries like so:

```
START: MongoDB-Atlas IAM Role access provisioning
FINISHED: MongoDB-Atlas IAM Role access provisioning
Role arn:aws:iam::aws-account-id:role/ap3-some-application-main roles-updated
```

If you have access to the Administrative interface of MongoDB Atlas, you will see within the ***Security - Database Access*** section of your Atlas project, the IAM Role(s) for the application listed.
