package scanner

import (
	"context"
	"github.com/Fufuhu/go-clamav/config"
	"github.com/Fufuhu/go-clamav/internal/db/clients/dynamodb"
	"github.com/Fufuhu/go-clamav/internal/model"
	"github.com/Fufuhu/go-clamav/internal/objects/clients/s3"
	"github.com/Fufuhu/go-clamav/internal/queue/clients"
	"github.com/Fufuhu/go-clamav/internal/virus_scan/clients/clamav"
	"github.com/stretchr/testify/assert"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestNewScanner(t *testing.T) {
	cfg, err := config.GetConfig()
	assert.Nil(t, err)
	assert.NotNil(t, cfg)

	ctx := context.Background()
	s3Client, err := s3.NewClient(*cfg, ctx)
	assert.Nil(t, err)
	assert.NotNil(t, s3Client)

	dynamoClient, err := dynamodb.NewClient(*cfg, ctx)
	assert.Nil(t, err)
	assert.NotNil(t, dynamoClient)

	clamdClient := clamav.NewClient(*cfg)
	assert.NotNil(t, clamdClient)

	scanner := NewScanner(dynamoClient, s3Client, clamdClient)
	assert.NotNil(t, scanner)
}

// TestJudge clamdの応答が、記録するスキャン結果とエラーに正しく変換されることを確認するテスト
func TestJudge(t *testing.T) {
	limitExceeded := "stream: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n"
	tests := []struct {
		name       string
		response   string
		scanResult string
		message    string
		hasError   bool
	}{
		{"正常", clamav.ResultOK, model.ScanResultClean, "-", false},
		{"感染", clamav.ResultEicarInfected, model.ScanResultInfected, clamav.ResultEicarInfected, false},
		{"上限超過", limitExceeded, model.ScanResultUnscanned, limitExceeded, false},
		{"空の応答", "", "", "", true},
		{"エラー", "INSTREAM size limit exceeded. ERROR\n", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanResult, message, err := judge(clamav.Result{Message: tt.response})
			assert.Equal(t, tt.hasError, err != nil)
			assert.Equal(t, tt.scanResult, scanResult)
			assert.Equal(t, tt.message, message)
		})
	}
}

// TestScanner_Process_ExceedsStreamMaxLength StreamMaxLengthを超えるファイルが、clamdに送られずに未検査として両方のテーブルに記録されることを確認するテスト
func TestScanner_Process_ExceedsStreamMaxLength(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")

	s3Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.FormatInt(clamav.StreamMaxLength+1, 10))
		w.WriteHeader(http.StatusOK)
	}))
	defer s3Server.Close()

	var items []string
	dynamoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		items = append(items, string(body))
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = w.Write([]byte("{}"))
	}))
	defer dynamoServer.Close()

	cfg := config.Configuration{
		Region:                "ap-northeast-1",
		S3BaseUrl:             s3Server.URL,
		DynamoDBBaseUrl:       dynamoServer.URL,
		DynamoDBTable:         "ScanResults",
		DynamoDBTableInfected: "InfectedScanResults",
		// 接続できないポートを指定し、clamdに送ろうとした場合は失敗させる
		ClamdHost: "127.0.0.1",
		ClamdPort: 1,
	}
	ctx := context.Background()
	s3Client, err := s3.NewClient(cfg, ctx)
	assert.Nil(t, err)
	dynamoClient, err := dynamodb.NewClient(cfg, ctx)
	assert.Nil(t, err)
	scanner := NewScanner(dynamoClient, s3Client, clamav.NewClient(cfg))

	err = scanner.Process(&clients.QueueMessage{Bucket: "test", Key: "large.zip"}, cfg, ctx)
	assert.Nil(t, err)
	assert.Len(t, items, 2)
	for i, table := range []string{"ScanResults", "InfectedScanResults"} {
		assert.Contains(t, items[i], `"TableName":"`+table+`"`)
		assert.Contains(t, items[i], `"Status":{"S":"unscanned"}`)
	}
}
