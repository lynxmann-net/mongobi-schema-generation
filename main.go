package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/aws/aws-sdk-go/service/secretsmanager"
	"github.com/aws/aws-sdk-go/service/ssm"
	"log"
	"os"
	"os/exec"
)

type secrets struct {
	Host    string `json:"MONGO_HOST"`
	Uri     string `json:"MONGO_URI"`
	User    string `json:"MONGO_USER"`
	Pass    string `json:"MONGO_PASS"`
	Schemas string `json:"MONGO_SCHEMAS"`
}

func getSecret(sess *session.Session) (*secrets, error) {
	var s secrets
	env := os.Getenv("MONGOBI_ENV")
	svc := secretsmanager.New(sess)
	result, err := svc.GetSecretValue(&secretsmanager.GetSecretValueInput{
		SecretId: aws.String(
			fmt.Sprintf("sysops/mongobi/%s/creds", env),
		),
	})
	if err != nil {
		return &s, err
	}
	err = json.Unmarshal([]byte(*result.SecretString), &s)
	if err != nil {
		return &s, err
	}

	return &s, nil
}

func getBucketId(sess *session.Session) (*string, error) {
	var s string
	svc := ssm.New(sess)
	result, err := svc.GetParameter(&ssm.GetParameterInput{
		Name: aws.String("mongobi-schemas-bucket"),
	})
	if err != nil {
		return &s, err
	}
	s = aws.StringValue(result.Parameter.Value)

	return &s, nil
}

func getFromMongo(sec *secrets, schema *string) error {
	cmd := exec.Command(
		"/usr/local/bin/mongodrdl",
		"--host", sec.Host,
		"--authenticationDatabase", "admin",
		"--ssl",
		"--username", sec.User,
		"--password", sec.Pass,
		"--db", aws.StringValue(schema),
		"-o", "/tmp/schema.drl",
	)
	err := cmd.Run()
	if err != nil {
		return err
	}
	log.Printf("retrieved schema %s", aws.StringValue(schema))

	return nil
}

func uploadToS3(sess *session.Session, schema, bucket *string) error {
	uploader := s3manager.NewUploader(sess)
	f, err := os.Open("/tmp/schema.drl")
	defer f.Close()
	if err != nil {
		return err
	}
	result, err := uploader.Upload(&s3manager.UploadInput{
		Bucket: bucket,
		Key:    aws.String(fmt.Sprintf("%s.drl", aws.StringValue(schema))),
		Body:   f,
	})
	if err != nil {
		return err
	}
	log.Printf("uploaded to %s", result.Location)

	return nil
}

func handler(ctx context.Context, in map[string]interface{}) (string, error) {
	log.Printf("start mongobi-schema-generation")

	// validate input
	if _, ok := in["schema"]; !ok {
		return "missing schema", nil
	}
	schema := in["schema"].(string)
	log.Printf("schema: %s", schema)

	// aws session
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-east-1"),
	}))

	// get upload bucket
	bucket, err := getBucketId(sess)
	if err != nil {
		return err.Error(), nil
	}

	// get secrets
	sec, err := getSecret(sess)
	if err != nil {
		return err.Error(), nil
	}

	// get schema
	err = getFromMongo(sec, &schema)
	if err != nil {
		return err.Error(), nil
	}

	// upload to S3
	uploadToS3(sess, &schema, bucket)

	log.Printf("end mongobi-schema-generation")
	return "SUCCESS", nil
}

func main() {
	lambda.Start(handler)
}
