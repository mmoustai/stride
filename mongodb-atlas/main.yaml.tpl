---
# Example for the reference api see README.md
project: ap3-{{ .Env }}
roles:
  - database: reference-api-main
    role: readWrite
  - database: campaigns
    role: read
