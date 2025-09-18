### Mongo schema (indexes) management script

this script must be run manually for each environment
it will ensure that all collections have necessary indexes

For dry run:
```
go run cmd/mongo-schema/mongo-schema.go
```

For actual run:
```
LEGIT=1 go run cmd/mongo-schema/mongo-schema.go
```
