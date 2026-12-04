package s3config

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"golang.org/x/net/http2"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"example.com/jkerp/erp/backend/utils"
)

var (
	SpaceName            string
	Region, Endpoint     string
	AccessKey, SecretKey string
	S3Client             *s3.Client
	S3Uploader           *manager.Uploader
	S3Downloader         *manager.Downloader
)

// InitS3Client initializes and configures the S3 client, uploader, and downloader.
func InitS3Client() {
	// Load environment variables
	SpaceName = utils.MustEnv("S3_SPACE_NAME")
	Region = utils.Env("S3_REGION", "us-east-1")
	Endpoint = utils.MustEnv("S3_ENDPOINT")
	AccessKey = utils.MustEnv("S3_ACCESS_KEY")
	SecretKey = utils.MustEnv("S3_SECRET_KEY")

	// Configure custom HTTP transport for performance
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	_ = http2.ConfigureTransport(tr)

	httpClient := &http.Client{
		Timeout:   60 * time.Second,
		Transport: tr,
	}

	// Load AWS config
	cfg, err := awscfg.LoadDefaultConfig(
		context.Background(),
		awscfg.WithRegion(Region),
		awscfg.WithHTTPClient(httpClient),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(AccessKey, SecretKey, "")),
	)
	if err != nil {
		panic("failed to load S3 config: " + err.Error())
	}

	// Create S3 client with endpoint
	S3Client = s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(Endpoint)
	})

	// Initialize uploader and downloader with tuned settings
	S3Uploader = manager.NewUploader(S3Client, func(u *manager.Uploader) {
		u.PartSize = 8 * 1024 * 1024
		u.Concurrency = 5
	})

	S3Downloader = manager.NewDownloader(S3Client, func(d *manager.Downloader) {
		d.PartSize = 8 * 1024 * 1024
		d.Concurrency = 5
	})
}

func TestS3Connection() {
	result, err := S3Client.ListBuckets(context.Background(), &s3.ListBucketsInput{})
	if err != nil {
		env := utils.Env("ENV", "LOCAL")
		if env == "PRODUCTION" {
			log.Fatalf("❌ S3 connection failed: %v", err)
		}
		log.Printf("⚠️  S3 connection failed (non-fatal in %s mode): %v", env, err)
		return
	}

	if len(result.Buckets) == 0 {
		log.Println("⚠️  No buckets found.")
	} else {
		log.Println("✅ Buckets found:")
		for _, b := range result.Buckets {
			log.Printf(" - %s", *b.Name)
		}
	}
}
