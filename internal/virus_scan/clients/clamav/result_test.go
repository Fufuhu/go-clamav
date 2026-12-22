package clamav

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestResult clamdの応答ごとに、どの結果と判定されるかを確認するテスト
func TestResult(t *testing.T) {
	tests := []struct {
		name          string
		message       string
		clean         bool
		limitExceeded bool
		infected      bool
	}{
		{"正常", ResultOK, true, false, false},
		{"感染", ResultEicarInfected, false, false, true},
		{"上限超過", "stream: Heuristics.Limits.Exceeded.MaxFileSize FOUND\n", false, true, false},
		{"空の応答", "", false, false, false},
		{"エラー", "INSTREAM size limit exceeded. ERROR\n", false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Result{Message: tt.message}
			assert.Equal(t, tt.clean, result.IsClean())
			assert.Equal(t, tt.limitExceeded, result.IsLimitExceeded())
			assert.Equal(t, tt.infected, result.IsInfected())
		})
	}
}

// TestStreamMaxLength StreamMaxLengthがclamdの設定ファイルの値と一致していることを確認するテスト
func TestStreamMaxLength(t *testing.T) {
	conf, err := os.ReadFile("../../../../clamav/conf.d/clamav.conf.template")
	assert.Nil(t, err)

	matches := regexp.MustCompile(`(?m)^StreamMaxLength (\S+)$`).FindSubmatch(conf)
	assert.Len(t, matches, 2)
	assert.Equal(t, fmt.Sprintf("%dM", StreamMaxLength/1024/1024), string(matches[1]))
}
