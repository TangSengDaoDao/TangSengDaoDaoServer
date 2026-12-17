package user

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TangSengDaoDao/TangSengDaoDaoServerLib/pkg/wkhttp"
	"github.com/stretchr/testify/assert"
)

func TestUploadWeb3PublicKeyRequiresPassword(t *testing.T) {
	// A stolen session alone must not reach the database to bind a recovery key.
	u := &User{}
	r := wkhttp.New()
	r.POST("/bind", func(c *wkhttp.Context) { c.Set("uid", "admin"); u.uploadWeb3PublicKey(c) })
	req := httptest.NewRequest(http.MethodPost, "/bind", strings.NewReader(`{"web3_public_key":"untrusted-key"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "绑定公钥需要验证当前密码")
}
