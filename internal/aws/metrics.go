package aws

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

// GetCPUUsage fetches the average CPU metrics from CloudWatch
func GetCPUUsage(instanceID string) (float64, error) {
	ctx := context.TODO()

	// 1. Manually load credentials from your .env variables
	staticProvider := credentials.NewStaticCredentialsProvider(
		os.Getenv("AWS_ACCESS_KEY_ID"),
		os.Getenv("AWS_SECRET_ACCESS_KEY"),
		"",
	)

	// 2. Load the config with the custom credentials provider
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(os.Getenv("AWS_REGION")),
		config.WithCredentialsProvider(staticProvider),
	)
	if err != nil {
		return 0, fmt.Errorf("unable to load SDK config: %v", err)
	}

	cwClient := cloudwatch.NewFromConfig(cfg)

	// 3. Define the time window (last 5 minutes)
	endTime := time.Now()
	startTime := endTime.Add(-5 * time.Minute)

	input := &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String("AWS/EC2"),
		MetricName: aws.String("CPUUtilization"),
		Dimensions: []types.Dimension{
			{
				Name:  aws.String("InstanceId"),
				Value: aws.String(instanceID),
			},
		},
		StartTime:  aws.Time(startTime),
		EndTime:    aws.Time(endTime),
		Period:     aws.Int32(300), 
		Statistics: []types.Statistic{types.StatisticAverage},
		Unit:       types.StandardUnitPercent,
	}

	// 4. Fetch the metrics
	result, err := cwClient.GetMetricStatistics(ctx, input)
	if err != nil {
		return 0, fmt.Errorf("CloudWatch error: %v", err)
	}

	if len(result.Datapoints) == 0 {
		return 0.0, nil // No data yet, which is common for new instances
	}

	return *result.Datapoints[0].Average, nil
}