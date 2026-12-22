module github.com/omilevskyi/go/unhealthy-tgs

go 1.27

require (
	github.com/aws/aws-sdk-go-v2 v1.50.0
	github.com/aws/aws-sdk-go-v2/config v1.34.0
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 v1.67.0
	github.com/go-jose/go-jose/v4 v4.1.9
	github.com/go-openapi/testify/v2 v2.8.1
	github.com/mattn/go-isatty v0.0.24
	github.com/omilevskyi/go v0.1.47
	golang.org/x/sync v0.25.0
)

require (
	github.com/aws/aws-sdk-go-v2/credentials v1.22.0 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.14 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.17 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.17 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.29 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.0 // indirect
	github.com/aws/smithy-go v1.30.1 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/omilevskyi/go => github.com/omilevskyi/go v0.1.46
