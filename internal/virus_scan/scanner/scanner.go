package scanner

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Fufuhu/go-clamav/config"
	"github.com/Fufuhu/go-clamav/internal/db/clients/dynamodb"
	"github.com/Fufuhu/go-clamav/internal/logging"
	"github.com/Fufuhu/go-clamav/internal/model"
	"github.com/Fufuhu/go-clamav/internal/objects/clients/s3"
	"github.com/Fufuhu/go-clamav/internal/queue/clients"
	"github.com/Fufuhu/go-clamav/internal/virus_scan/clients/clamav"
	"go.uber.org/zap"
)

type Scanner struct {
	dynamodbClient *dynamodb.Client
	s3Client       *s3.Client
	clamdClient    *clamav.Client
}

func (s *Scanner) Scan() (model.ScanResult, error) {
	return model.ScanResult{}, nil
}

func (s *Scanner) Process(message clients.QueueMessageInterface, conf config.Configuration, ctx context.Context) error {
	logger := logging.GetLogger()
	defer logger.Sync()

	// 対象外ファイルをスキップ
	if ok, err := message.IsTargetFile(conf); err != nil {
		logger.Warn("ファイルの対象外判定に失敗しました")
		logger.Error(err.Error())
		return err
	} else if !ok {
		logger.Info("ファイルが対象外のためスキップします",
			zap.String("Bucket", message.GetBucket()),
			zap.String("Key", message.GetKey()))
		return nil
	}

	file, size, err := s.s3Client.GetObject(ctx, message)
	if err != nil {
		logger.Warn("S3オブジェクトの取得に失敗しました")
		logger.Error(err.Error())
		return err
	}
	defer func(file io.ReadCloser) {
		err := file.Close()
		if err != nil {
			logger.Error("ファイルのクローズに失敗しました")
			logger.Error(err.Error())
		}
	}(file)

	logger.Info("ファイルの取得に成功しました")

	scanResult := &model.ScanResult{}
	scanResult.Key = message.GetKey()
	scanResult.Bucket = message.GetBucket()
	scanResult.ReceiptHandle = message.GetReceiptHandle()

	if size > clamav.StreamMaxLength {
		// clamdに送っても途中で切断されるため、送らずに未検査として記録する
		scanResult.ScanResult = model.ScanResultUnscanned
		scanResult.Message = fmt.Sprintf("file size (%d bytes) exceeds StreamMaxLength (%d bytes)", size, clamav.StreamMaxLength)
	} else {
		logger.Info("ファイルのスキャンを開始します")

		result, err := s.clamdClient.Scan(file)
		if err == nil {
			scanResult.ScanResult, scanResult.Message, err = judge(result)
		}
		if err != nil {
			logger.Warn("ファイルのスキャンに失敗しました")
			logger.Error(err.Error())
			return err
		}
	}
	scanResult.ScannedAt = time.Now().Format(time.RFC3339)

	switch scanResult.ScanResult {
	case model.ScanResultClean:
		logger.Info("ファイルは感染していません",
			zap.String("Bucket", message.GetBucket()),
			zap.String("Key", message.GetKey()))
	case model.ScanResultUnscanned:
		logger.Warn("ファイルを検査しきれませんでした",
			zap.String("Bucket", message.GetBucket()),
			zap.String("Key", message.GetKey()),
			zap.String("Message", scanResult.Message))
	case model.ScanResultInfected:
		logger.Info("ファイルは感染しています",
			zap.String("Bucket", message.GetBucket()),
			zap.String("Key", message.GetKey()),
			zap.String("Message", scanResult.Message),
		)
	}

	_, err = s.dynamodbClient.PutScanResult(ctx, scanResult)
	if err != nil {
		logger.Error("スキャン結果の保存に失敗しました",
			zap.String("Bucket", message.GetBucket()),
			zap.String("Key", message.GetKey()))
		logger.Error(err.Error())
		return err
	}

	return nil
}

// judge judge関数はclamdの応答を、DynamoDBに記録するスキャン結果とメッセージに変換する
// 検査の結果と判断できない応答(clamdの停止による空の応答など)はエラーにし、メッセージの再配信に任せる
func judge(result clamav.Result) (string, string, error) {
	switch {
	case result.IsClean():
		return model.ScanResultClean, "-", nil
	case result.IsLimitExceeded():
		return model.ScanResultUnscanned, result.Message, nil
	case result.IsInfected():
		return model.ScanResultInfected, result.Message, nil
	default:
		return "", "", fmt.Errorf("clamdの応答からスキャン結果を判断できません: %q", result.Message)
	}
}

func NewScanner(dynamodbClient *dynamodb.Client, s3Client *s3.Client, clamdClient *clamav.Client) Scanner {
	return Scanner{
		dynamodbClient: dynamodbClient,
		s3Client:       s3Client,
		clamdClient:    clamdClient,
	}
}
