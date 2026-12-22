package s3

import (
	"context"
	"github.com/Fufuhu/go-clamav/config"
	"github.com/Fufuhu/go-clamav/internal/queue/clients"
	"github.com/stretchr/testify/assert"
	"io"
	"testing"
)

func TestNewClient(t *testing.T) {
	conf := config.Configuration{
		S3BaseUrl: "http://localhost:8333",
	}

	ctx := context.Background()
	client, err := NewClient(conf, ctx)
	assert.NotNil(t, client)
	assert.Nil(t, err)
}

// TestClient_ManipulateObject PutObject関数にてS3オブジェクトをアップロード、削除するテスト
func TestClient_ManipulateObject(t *testing.T) {
	conf := config.Configuration{
		S3BaseUrl: "http://127.0.0.1:8333",
		Region:    "ap-northeast-1",
	}

	ctx := context.Background()
	client, err := NewClient(conf, ctx)
	assert.Nil(t, err)
	assert.NotNil(t, client)

	s3Object := clients.QueueMessage{
		Bucket: "test",
		Key:    "test",
	}
	t.Run("PutObject", func(t *testing.T) {
		objectBody := []byte("test")
		err = client.PutObject(ctx, objectBody, &s3Object)
		assert.Nil(t, err)
	})

	t.Run("GetObject", func(t *testing.T) {
		reader, size, err := client.GetObject(ctx, &s3Object)
		assert.Nil(t, err)
		assert.NotNil(t, reader)
		assert.Equal(t, int64(len("test")), size)
		defer func(reader io.ReadCloser) {
			err := reader.Close()
			if err != nil {
				t.Fail()
			}
		}(reader)

		body, err := io.ReadAll(reader)
		assert.Nil(t, err)
		assert.Equal(t, "test", string(body))
	})

	t.Run("DeleteObject", func(t *testing.T) {
		err = client.DeleteObject(ctx, &s3Object)
		assert.Nil(t, err)
	})
}
