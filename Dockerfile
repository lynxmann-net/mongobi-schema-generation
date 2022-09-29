FROM public.ecr.aws/lambda/go:1 as build
RUN yum install -y golang
ADD go.mod go.sum ./
RUN go mod download
ADD *.go .
RUN go build -o /main
FROM public.ecr.aws/lambda/go:1
RUN \
	curl -LO https://info-mongodb-com.s3.amazonaws.com/mongodb-bi/v2/mongodb-bi-linux-x86_64-amazon2-v2.14.5.tgz && \
	tar zxf mongodb-bi-linux-x86_64-amazon2-v2.14.5.tgz && \
	cp ./mongodb-bi-linux-x86_64-amazon2-v2.14.5/bin/* /usr/local/bin
COPY --from=build /main ${LAMBDA_TASK_ROOT}
CMD ["main"]
