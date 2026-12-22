package clamav

import (
	"fmt"
	"github.com/Fufuhu/go-clamav/config"
	"github.com/stretchr/testify/assert"
	"io"
	"os"
	"testing"
)

func TestNewClient(t *testing.T) {
	conf, err := config.GetConfig()
	assert.Nil(t, err)
	assert.NotNil(t, conf)

	client := NewClient(*conf)
	assert.NotNil(t, client)
}

func TestClient_GetAddress(t *testing.T) {
	conf, err := config.GetConfig()
	assert.Nil(t, err)
	assert.NotNil(t, conf)

	client := NewClient(*conf)
	assert.NotNil(t, client)

	address := client.GetAddress()
	assert.NotEmpty(t, address)
	assert.Equal(t, "localhost:3310", address)
}

type MockReader struct {
	Count int
}

func (m MockReader) Read(buf []byte) (n int, err error) {
	return 0, io.EOF
}

type ErrorMockReader struct{}

func (m ErrorMockReader) Read(buf []byte) (n int, err error) {
	return 0, io.ErrUnexpectedEOF
}

type InfectedMockReader struct {
	Count int
}

func TestClient_Scan(t *testing.T) {
	conf, err := config.GetConfig()
	assert.Nil(t, err)
	assert.NotNil(t, conf)

	client := NewClient(*conf)
	assert.NotNil(t, client)

	t.Run("正常ファイル", func(t *testing.T) {

		mockReader := MockReader{Count: 1}

		// テスト用のバイト列を作成
		result, err := client.Scan(mockReader)
		assert.Nil(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, ResultOK, result.Message)
		fmt.Println(result)
	})

	t.Run("EICAR感染ファイル", func(t *testing.T) {
		eicar, err := os.Open("eicar.txt")
		assert.Nil(t, err)
		assert.NotNil(t, eicar)

		result, err := client.Scan(eicar)
		assert.Nil(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, ResultEicarInfected, result.Message)
		fmt.Println(result)
	})

	t.Run("読み込みが途中で失敗したファイル", func(t *testing.T) {
		_, err := client.Scan(ErrorMockReader{})
		assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
	})

}
