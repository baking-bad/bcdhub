package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/baking-bad/bcdhub/internal/models/mock"
	"github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func postForkBody(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registerTestValidations(t)

	ctrl := gomock.NewController(t)
	repo := mock.NewMockGeneralRepository(ctrl)
	repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()
	contexts := config.Contexts{types.Mainnet: &config.Context{Storage: repo}}

	router := gin.New()
	router.POST("/v1/fork", ForkContract(contexts))

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/fork", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })
	return recorder
}

// A fork request needs a script, or an address with its network: anything
// else is a client error caught by binding, not a 500.
func TestForkContract_RequestWithoutScriptSourceIsBadRequest(t *testing.T) {
	for name, body := range map[string]string{
		"neither script nor address":     `{"storage":{}}`,
		"empty script and address":       `{"script":"","address":"","storage":{}}`,
		"network without address":        `{"network":"mainnet","storage":{}}`,
		"address without network":        `{"address":"KT1BvVxWM6cjFuJNet4R9m64VDCN2iMvjuGE","storage":{}}`,
		"script and address, no network": `{"script":"[]","address":"KT1BvVxWM6cjFuJNet4R9m64VDCN2iMvjuGE","storage":{}}`,
		"implicit account address":       `{"address":"tz1KqTpEZ7Yob7QbPE4Hy4Wo8fHG8LhKxZSx","network":"mainnet","storage":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := postForkBody(t, body)
			require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		})
	}
}

// A script alone is still enough, and a network sent along with it is
// ignored as before.
func TestForkContract_ScriptWithoutAddressIsAccepted(t *testing.T) {
	const script = `"[{\"prim\":\"parameter\",\"args\":[{\"prim\":\"unit\"}]},{\"prim\":\"storage\",\"args\":[{\"prim\":\"nat\"}]},{\"prim\":\"code\",\"args\":[[{\"prim\":\"FAILWITH\"}]]}]"`
	for name, body := range map[string]string{
		"script":             `{"script":` + script + `,"storage":{"@nat_1":"5"}}`,
		"script and network": `{"script":` + script + `,"network":"mainnet","storage":{"@nat_1":"5"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := postForkBody(t, body)
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		})
	}
}

// A script the client sent that cannot be parsed, or has no storage section,
// is a client error: a 400, not a 500 with a Sentry event or a panic.
func TestForkContract_InvalidScriptIsBadRequest(t *testing.T) {
	for name, script := range map[string]string{
		"not json":           `"not json"`,
		"unknown storage":    `"[{\"prim\":\"parameter\",\"args\":[{\"prim\":\"unit\"}]},{\"prim\":\"storage\",\"args\":[{\"prim\":\"foo\"}]},{\"prim\":\"code\",\"args\":[[{\"prim\":\"FAILWITH\"}]]}]"`,
		"no storage section": `"[{\"prim\":\"parameter\",\"args\":[{\"prim\":\"unit\"}]},{\"prim\":\"code\",\"args\":[[{\"prim\":\"FAILWITH\"}]]}]"`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := postForkBody(t, `{"script":`+script+`,"storage":{}}`)
			require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		})
	}
}
