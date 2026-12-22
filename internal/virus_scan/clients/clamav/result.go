package clamav

import "strings"

const ResultOK = "stream: OK\n"
const ResultEicarInfected = "stream: Win.Test.EICAR_HDB-1 FOUND\n"

// resultLimitExceededPrefix AlertExceedsMaxが有効なclamdが、上限を超えて検査しきれなかったファイルに返す応答の接頭辞
const resultLimitExceededPrefix = "stream: Heuristics.Limits.Exceeded"
const resultFoundSuffix = " FOUND\n"

type Result struct {
	Message string
}

// IsClean IsClean関数はファイルが最後まで検査され、何も検出されなかったかどうかを返す
func (r Result) IsClean() bool {
	return r.Message == ResultOK
}

// IsLimitExceeded IsLimitExceeded関数はclamdの上限を超えたためにファイルを検査しきれなかったかどうかを返す
func (r Result) IsLimitExceeded() bool {
	return strings.HasPrefix(r.Message, resultLimitExceededPrefix)
}

// IsInfected IsInfected関数はファイルからウイルスが検出されたかどうかを返す
func (r Result) IsInfected() bool {
	return strings.HasSuffix(r.Message, resultFoundSuffix) && !r.IsLimitExceeded()
}
