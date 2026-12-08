package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/baking-bad/bcdhub/internal/bcd/ast"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/baking-bad/bcdhub/internal/models/mock"
	"github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// A user script with a non-comparable ticket content is a client error: it
// must map to 400, not to 500 with a Sentry event.
func TestForkScript_NonComparableTicketIsBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockGeneralRepository(ctrl)
	repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()

	for _, storage := range []string{
		`{"prim":"ticket","args":[{"prim":"ticket","args":[{"prim":"nat"}]}]}`,
		`{"prim":"ticket","args":[null]}`,
	} {
		script, err := ast.NewScript([]byte(`[{"prim":"parameter","args":[{"prim":"unit"}]},{"prim":"storage","args":[` + storage + `]},{"prim":"code","args":[[{"prim":"FAILWITH"}]]}]`))
		require.NoError(t, err)

		_, err = script.StorageType()
		require.ErrorIs(t, err, consts.ErrTypeIsNotComparable)
		require.Equal(t, http.StatusBadRequest, getErrorCode(err, repo), storage)
	}
}

// A user script whose type has the wrong number of arguments is a client
// error too.
func TestForkScript_InvalidArgsCountIsBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockGeneralRepository(ctrl)
	repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()

	for _, storage := range []string{
		`{"prim":"option"}`,
		`{"prim":"or","args":[{"prim":"nat"}]}`,
	} {
		script, err := ast.NewScript([]byte(`[{"prim":"parameter","args":[{"prim":"unit"}]},{"prim":"storage","args":[` + storage + `]},{"prim":"code","args":[[{"prim":"FAILWITH"}]]}]`))
		require.NoError(t, err)

		_, err = script.StorageType()
		require.ErrorIs(t, err, consts.ErrInvalidArgsCount)
		require.Equal(t, http.StatusBadRequest, getErrorCode(err, repo), storage)
	}
}

// /v1/michelson parses a user script as well: an invalid storage type must be
// a 400 there too, not a blanket 500.
func TestCodeFromMichelson_InvalidStorageTypeIsBadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, code := range []string{
		"parameter unit; storage (option); code { FAILWITH };",
		"parameter unit; storage (or nat); code { FAILWITH };",
	} {
		t.Run(code, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock.NewMockGeneralRepository(ctrl)
			repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()

			contexts := config.Contexts{types.Mainnet: &config.Context{Storage: repo}}

			router := gin.New()
			router.POST("/v1/michelson", func(c *gin.Context) {
				c.Set("contexts", contexts)
			}, CodeFromMichelson())

			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/michelson", strings.NewReader(code))
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		})
	}
}

// A malformed user script sent to /v1/fork is a client error: it must be a
// 400, not a 500 with a Sentry event, and must never panic.
func TestForkContract_InvalidUserScriptIsBadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	registerTestValidations(t)

	for name, script := range map[string]string{
		"not json":        `not-json`,
		"empty script":    `[]`,
		"no storage":      `[{"prim":"parameter","args":[{"prim":"unit"}]}]`,
		"unknown section": `[{"prim":"foo","args":[]}]`,
		"not a micheline": `{"a":1}`,
		"null section":    `[null]`,
		"null storage":    `[{"prim":"storage","args":[null]}]`,
		"null constant":   `[{"prim":"storage","args":[{"prim":"constant","args":[null]}]}]`,
		"sapling_state":   `[{"prim":"storage","args":[{"prim":"sapling_state","args":[{"string":"x"}]}]}]`,
		"sapling_tx":      `[{"prim":"storage","args":[{"prim":"sapling_transaction","args":[{"string":"x"}]}]}]`,
	} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock.NewMockGeneralRepository(ctrl)
			repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()

			contexts := config.Contexts{types.Mainnet: &config.Context{Storage: repo}}

			router := gin.New()
			router.POST("/v1/fork", ForkContract(contexts))

			body, err := json.Marshal(map[string]any{
				"script":  script,
				"storage": map[string]any{},
			})
			require.NoError(t, err)

			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/fork", bytes.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })

			require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		})
	}
}

// A valid user script still forks.
func TestForkContract_ValidUserScript(t *testing.T) {
	gin.SetMode(gin.TestMode)
	registerTestValidations(t)

	ctrl := gomock.NewController(t)
	repo := mock.NewMockGeneralRepository(ctrl)
	contexts := config.Contexts{types.Mainnet: &config.Context{Storage: repo}}

	router := gin.New()
	router.POST("/v1/fork", ForkContract(contexts))

	body, err := json.Marshal(map[string]any{
		"script":  `[{"prim":"parameter","args":[{"prim":"unit"}]},{"prim":"storage","args":[{"prim":"nat"}]},{"prim":"code","args":[[{"prim":"FAILWITH"}]]}]`,
		"storage": map[string]any{"@nat_1": "5"},
	})
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/fork", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
}

func postFork(t *testing.T, script string, storage map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registerTestValidations(t)

	ctrl := gomock.NewController(t)
	repo := mock.NewMockGeneralRepository(ctrl)
	repo.EXPECT().IsRecordNotFound(gomock.Any()).Return(false).AnyTimes()
	contexts := config.Contexts{types.Mainnet: &config.Context{Storage: repo}}

	router := gin.New()
	router.POST("/v1/fork", ForkContract(contexts))

	body, err := json.Marshal(map[string]any{"script": script, "storage": storage})
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/fork", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })
	return recorder
}

const stringStorageScript = `[{"prim":"parameter","args":[{"prim":"unit"}]},{"prim":"storage","args":[{"prim":"string"}]},{"prim":"code","args":[[{"prim":"FAILWITH"}]]}]`

// A string storage value with characters JSON must escape is returned as
// valid Micheline holding the same string, not as an empty 200.
func TestForkContract_StringStorageIsEscaped(t *testing.T) {
	for _, value := range []string{`a"b`, `a\b`, "a\nb"} {
		t.Run(value, func(t *testing.T) {
			recorder := postFork(t, stringStorageScript, map[string]any{"@string_1": value})
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

			var response struct {
				Storage struct {
					String string `json:"string"`
				} `json:"storage"`
			}
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response), recorder.Body.String())
			require.Equal(t, value, response.Storage.String)
		})
	}
}

// A non-string value for a string storage is a client error.
func TestForkContract_NonStringStorageValueIsBadRequest(t *testing.T) {
	recorder := postFork(t, stringStorageScript, map[string]any{"@string_1": 5})
	require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
}

// A storage section has exactly one type: a script with two is rejected
// even when values for both are given.
func TestForkContract_SeveralStorageTypesIsBadRequest(t *testing.T) {
	recorder := postFork(t,
		`[{"prim":"parameter","args":[{"prim":"unit"}]},{"prim":"storage","args":[{"prim":"nat"},{"prim":"nat"}]},{"prim":"code","args":[[{"prim":"FAILWITH"}]]}]`,
		map[string]any{"@nat_1": "5", "@nat_2": "6"},
	)
	require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
	require.Contains(t, recorder.Body.String(), "exactly one type")
}
