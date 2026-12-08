package handlers

import (
	"context"
	stdJSON "encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/baking-bad/bcdhub/internal/bcd/ast"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/bcd/translator"
	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/gin-gonic/gin"
)

// ForkContract -
func ForkContract(ctxs config.Contexts) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req forkRequest
		if err := c.ShouldBindJSON(&req); handleError(c, ctxs.Any().Storage, err, http.StatusBadRequest) {
			return
		}

		response, err := buildStorageDataFromForkRequest(c.Request.Context(), ctxs, req)
		if err != nil {
			handleError(c, ctxs.Any().Storage, err, 0)
			return
		}
		c.SecureJSON(http.StatusOK, response)
	}
}

func buildStorageDataFromForkRequest(c context.Context, ctxs config.Contexts, req forkRequest) (*ForkResponse, error) {
	var err error
	var scriptData []byte

	if req.Script != "" {
		scriptData = []byte(req.Script)
	} else {
		ctx, err := ctxs.Get(req.NetworkID())
		if err != nil {
			return nil, err
		}
		symLink, err := getCurrentSymLink(c, ctx.Blocks)
		if err != nil {
			return nil, err
		}
		scriptData, err = getScriptBytes(c, ctx.Cache, req.Address, symLink)
		if err != nil {
			return nil, err
		}
	}

	script, err := ast.NewScript(scriptData)
	if err != nil {
		return nil, scriptError(req, err)
	}

	storageType, err := script.StorageType()
	if err != nil {
		return nil, scriptError(req, err)
	}
	switch len(storageType.Nodes) {
	case 0:
		return nil, scriptError(req, errors.New("script has no storage section"))
	case 1:
	default:
		return nil, scriptError(req, errors.New("storage must have exactly one type"))
	}

	if storageType.Nodes[0].IsPrim(consts.PAIR) {
		req.Storage = map[string]interface{}{
			storageType.Nodes[0].GetName(): req.Storage,
		}
	}
	if err = storageType.FromJSONSchema(req.Storage); err != nil {
		return nil, err
	}

	storage, err := storageType.ToParameters("")
	if err != nil {
		return nil, err
	}

	return &ForkResponse{
		Script:  scriptData,
		Storage: storage,
	}, nil
}

// scriptError marks a parse failure of a script the client sent as a client
// error (400). A script loaded by address comes from our database, so its
// failure stays a server error.
func scriptError(req forkRequest, err error) error {
	if req.Script != "" {
		return fmt.Errorf("%w: %w", consts.ErrValidation, err)
	}
	return err
}

// CodeFromMichelson -
func CodeFromMichelson() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.MustGet("contexts").(config.Contexts)

		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1024*1024))
		if handleError(c, ctx.Any().Storage, err, http.StatusBadRequest) {
			return
		}

		t, err := translator.NewConverter()
		if handleError(c, ctx.Any().Storage, err, http.StatusBadRequest) {
			return
		}
		micheline, err := t.FromString(string(body))
		if handleError(c, ctx.Any().Storage, err, http.StatusBadRequest) {
			return
		}

		response := CodeFromMichelsonResponse{
			Script:  stdJSON.RawMessage(micheline),
			Storage: CodeFromMichelsonStorage{},
		}

		script, err := ast.NewScript(response.Script)
		if handleError(c, ctx.Any().Storage, err, 0) {
			return
		}

		storageType, err := script.StorageType()
		if handleError(c, ctx.Any().Storage, err, 0) {
			return
		}

		schema, err := storageType.ToJSONSchema()
		if handleError(c, ctx.Any().Storage, err, 0) {
			return
		}
		response.Storage.Schema = schema

		docs, err := storageType.GetEntrypointsDocs()
		if handleError(c, ctx.Any().Storage, err, 0) {
			return
		}
		if len(docs) > 0 {
			response.Storage.Type = docs[0].Type
		}

		response.Storage.DefaultModel = make(ast.JSONModel)
		storageType.GetJSONModel(response.Storage.DefaultModel)

		c.SecureJSON(http.StatusOK, response)
	}
}
