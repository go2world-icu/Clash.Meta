package resource

import "github.com/metacubex/mihomo/common/utils"

type refreshParseAdmission func(payload []byte) (release func(), err error)

var AdmitRefreshParse refreshParseAdmission

func (f *Fetcher[V]) loadRefreshedBuf(buf []byte, hash utils.HashType, updateFile bool) (V, bool, error) {
	return f.loadBufWithAdmission(buf, hash, updateFile, AdmitRefreshParse)
}
