# ap3-reference-api-go

## Adding repository topics

https://docs.github.com/en/github/administering-a-repository/classifying-your-repository-with-topics

## Overview

This repo is meant to make it really easy to create a new AP3 GO API. Check [our docs](https://github.com/autopilot3/ap3-docs/blob/master/api/HOW_TO_CREATE_NEW_API.md) for a walk-through on how to get started.

As a quick start replace `reference-api` with `something-api`, then add services and handlers. You will also need to initialise the staging config:
```
../ap3-dev-tools/edit-env/edit-env.sh stg v3-something-api
```

This config file should look like this:
```
# configs
AP3_SOME_SERVICE_MONGO_URL: "mongodb+src://...."
AP3_SOME_SERVICE_MONGO_DB: "something"
```

Also remember to update the port this new API is listening to. Inside cmd/main.go it has the port number. Please update the [mapping document](https://github.com/autopilot3/ap3-docs/blob/master/api/LOCAL_PORT_MAPPING.md) by adding a port to the new API you are writing. This will allow devs to seamlessly run all the API's on their local system without having conflicts.
