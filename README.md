# docker-mongobi-schema-generation

Lambda function for generating schema files for MongoBI Connector.

Function input
```
'{"schema": "schema-name"}'
```

Uploads to an S3 bucket defined in SSM parameter mongobi-schemas-bucket.
