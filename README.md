# docker-mongobi-schema-generation

Lambda function for generating schema files for MongoBI Connector.

Example invocation:
```
aws lambda invoke --cli-binary-format raw-in-base64-out --function-name mongobi-schema-generation --payload '{"schema":"SCHEMA-NAME"}' /tmp/outfile
```

Uploads to an S3 bucket defined in SSM parameter mongobi-schemas-bucket.
